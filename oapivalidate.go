package aio

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Piggey/aio/internal/openapi"
)

var (
	validateFormats = map[string]openapi.DataFormat{
		"email":            openapi.DataFormatEmail,
		"uuid":             openapi.DataFormatUUID,
		"uuid4":            openapi.DataFormatUUID,
		"uuid_rfc4122":     openapi.DataFormatUUID,
		"uuid4_rfc4122":    openapi.DataFormatUUID,
		"url":              openapi.DataFormatURI,
		"http_url":         openapi.DataFormatURI,
		"uri":              openapi.DataFormatURI,
		"hostname":         openapi.DataFormatHostname,
		"hostname_rfc1123": openapi.DataFormatHostname,
		"ipv4":             openapi.DataFormatIPv4,
		"ipv6":             openapi.DataFormatIPv6,
	}

	datetimeFormats = map[string]openapi.DataFormat{
		time.DateOnly: openapi.DataFormatDate,
		time.RFC3339:  openapi.DataFormatDateTime,
	}

	oneOfValueRegexp = regexp.MustCompile(`'[^']*'|\S+`)
)

func withValidateRules(schema openapi.SchemaSimpleOrRef, validateTag string) openapi.SchemaSimpleOrRef {
	if validateTag == "" {
		return schema
	}

	rules := strings.Split(validateTag, ",")
	return withRules(schema, rules)
}

func withRules(schema openapi.SchemaSimpleOrRef, rules []string) openapi.SchemaSimpleOrRef {
	if schema.Ref != "" {
		return schema
	}

	diveIndex := slices.Index(rules, "dive")
	if diveIndex >= 0 {
		elemRules := rules[diveIndex+1:]
		rules = rules[:diveIndex]
		schema = withItemRules(schema, elemRules)
	}

	for _, rule := range rules {
		name, param, _ := strings.Cut(rule, "=")
		schema = withRule(schema, name, param)
	}

	return schema
}

func withItemRules(schema openapi.SchemaSimpleOrRef, elemRules []string) openapi.SchemaSimpleOrRef {
	if schema.Type != openapi.DataTypeArray || schema.Items == nil {
		return schema
	}

	items := withRules(*schema.Items, elemRules)
	schema.Items = &items
	return schema
}

func withRule(schema openapi.SchemaSimpleOrRef, name string, param string) openapi.SchemaSimpleOrRef {
	switch name {
	case "min", "gte":
		return withLowerBound(schema, param, false)
	case "gt":
		return withLowerBound(schema, param, true)
	case "max", "lte":
		return withUpperBound(schema, param, false)
	case "lt":
		return withUpperBound(schema, param, true)
	case "len":
		schema = withLowerBound(schema, param, false)
		return withUpperBound(schema, param, false)
	case "oneof":
		return withEnum(schema, param)
	case "datetime":
		return withFormat(schema, datetimeFormats[param])
	default:
		return withFormat(schema, validateFormats[name])
	}
}

func withLowerBound(schema openapi.SchemaSimpleOrRef, param string, exclusive bool) openapi.SchemaSimpleOrRef {
	switch {
	case isNumberSchema(schema):
		value, err := strconv.ParseFloat(param, 64)
		if err != nil {
			return schema
		}

		if exclusive {
			schema.ExclusiveMinimum = &value
			return schema
		}

		schema.Minimum = &value

	case isLengthSchema(schema):
		count, err := strconv.Atoi(param)
		if err != nil {
			return schema
		}

		if exclusive {
			count++
		}

		if schema.Type == openapi.DataTypeArray {
			schema.MinItems = &count
			return schema
		}

		schema.MinLength = &count
	}

	return schema
}

func withUpperBound(schema openapi.SchemaSimpleOrRef, param string, exclusive bool) openapi.SchemaSimpleOrRef {
	switch {
	case isNumberSchema(schema):
		value, err := strconv.ParseFloat(param, 64)
		if err != nil {
			return schema
		}

		if exclusive {
			schema.ExclusiveMaximum = &value
			return schema
		}

		schema.Maximum = &value

	case isLengthSchema(schema):
		count, err := strconv.Atoi(param)
		if err != nil {
			return schema
		}

		if exclusive {
			count--
		}

		if schema.Type == openapi.DataTypeArray {
			schema.MaxItems = &count
			return schema
		}

		schema.MaxLength = &count
	}

	return schema
}

func withEnum(schema openapi.SchemaSimpleOrRef, param string) openapi.SchemaSimpleOrRef {
	values := oneOfValues(param)
	enum := make([]any, 0, len(values))

	for _, value := range values {
		switch schema.Type {
		case openapi.DataTypeString:
			enum = append(enum, value)
		case openapi.DataTypeInteger:
			number, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return schema
			}
			enum = append(enum, number)
		case openapi.DataTypeNumber:
			number, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return schema
			}
			enum = append(enum, number)
		default:
			return schema
		}
	}

	schema.Enum = enum
	return schema
}

func oneOfValues(param string) []string {
	matches := oneOfValueRegexp.FindAllString(param, -1)

	values := make([]string, 0, len(matches))
	for _, match := range matches {
		values = append(values, strings.Trim(match, "'"))
	}

	return values
}

func withFormat(schema openapi.SchemaSimpleOrRef, format openapi.DataFormat) openapi.SchemaSimpleOrRef {
	if format == "" || schema.Type != openapi.DataTypeString || schema.Format != "" {
		return schema
	}

	schema.Format = format
	return schema
}

func isNumberSchema(schema openapi.SchemaSimpleOrRef) bool {
	return schema.Type == openapi.DataTypeInteger || schema.Type == openapi.DataTypeNumber
}

func isLengthSchema(schema openapi.SchemaSimpleOrRef) bool {
	if schema.Type == openapi.DataTypeArray {
		return true
	}

	// validator counts bytes of []byte, but the schema describes it as a base64 string
	return schema.Type == openapi.DataTypeString && schema.Format != openapi.DataFormatByte
}
