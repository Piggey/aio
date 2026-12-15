package openapi

type DataFormat string

const (
	DataFormatInt32    DataFormat = "int32"
	DataFormatInt64    DataFormat = "int64"
	DataFormatFloat    DataFormat = "float"
	DataFormatDouble   DataFormat = "double"
	DataFormatByte     DataFormat = "byte"   // base64 encoded characters
	DataFormatBinary   DataFormat = "binary" // any sequence of octets
	DataFormatDate     DataFormat = "date"
	DataFormatDateTime DataFormat = "date-time"
	DataFormatPassword DataFormat = "password"
	DataFormatUUID     DataFormat = "uuid"
	DataFormatDecimal  DataFormat = "decimal" // fixed point decimal number
	DataFormatEmail    DataFormat = "email"
	DataFormatURI      DataFormat = "uri"
	DataFormatHostname DataFormat = "hostname"
	DataFormatIPv4     DataFormat = "ipv4"
	DataFormatIPv6     DataFormat = "ipv6"
)
