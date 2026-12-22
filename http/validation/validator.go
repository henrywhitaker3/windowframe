// Package validation
package validation

import (
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

type Validator struct {
	v *validator.Validate

	mu            *sync.Mutex
	errorMessages map[string]string
}

func New(options ...validator.Option) *Validator {
	if len(options) == 0 {
		options = append(options, validator.WithRequiredStructEnabled())
	}

	v := validator.New(options...)
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, _ := strings.Cut(fld.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})

	return &Validator{
		v:             v,
		mu:            &sync.Mutex{},
		errorMessages: map[string]string{},
	}
}

func (v *Validator) RegisterErrorMessage(tag string, message string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.errorMessages[tag] = message
}

func (v *Validator) RegisterTagNameFunc(f validator.TagNameFunc) {
	v.v.RegisterTagNameFunc(f)
}

func (v *Validator) RegisterValidation(tag string, f validator.Func) {
	v.v.RegisterValidation(tag, f)
}

func (v *Validator) Validate(req any) error {
	if req == nil {
		return nil
	}

	err := v.v.Struct(req)
	if err == nil {
		return nil
	}

	vErr, ok := err.(validator.ValidationErrors)
	if !ok {
		return err
	}

	if len(vErr) == 0 {
		return nil
	}

	out := Build()
	for _, ve := range vErr {
		out = out.With(ve.Field(), v.validationMessage(ve))
	}

	return out
}

func (v *Validator) validationMessage(fieldError validator.FieldError) string {
	tag := fieldError.Tag()
	v.mu.Lock()
	message, ok := v.errorMessages[tag]
	v.mu.Unlock()
	if ok {
		return message
	}

	param := fieldError.Param()
	switch tag {
	case "required":
		return "This field is required"
	case "required_if", "required_unless", "required_with", "required_with_all", "required_without", "required_without_all", "skip_unless":
		return "This field is required based on " + param
	case "excluded_if", "excluded_unless", "excluded_with", "excluded_with_all", "excluded_without", "excluded_without_all":
		return "This field must be omitted based on " + param
	case "isdefault":
		return "Must be the default value"
	case "len":
		return "Must have length or value " + param
	case "min", "gte":
		return "Must be at least " + param
	case "max", "lte":
		return "Must be at most " + param
	case "eq", "eq_ignore_case":
		return "Must equal " + param
	case "ne", "ne_ignore_case":
		return "Must not equal " + param
	case "gt":
		return "Must be greater than " + param
	case "lt":
		return "Must be less than " + param
	case "eqfield", "eqcsfield":
		return "Must equal " + param
	case "nefield", "necsfield":
		return "Must not equal " + param
	case "gtfield", "gtcsfield":
		return "Must be greater than " + param
	case "gtefield", "gtecsfield":
		return "Must be at least " + param
	case "ltfield", "ltcsfield":
		return "Must be less than " + param
	case "ltefield", "ltecsfield":
		return "Must be at most " + param
	case "contains", "containsrune":
		return "Must contain " + param
	case "containsany":
		return "Must contain at least one character from " + param
	case "excludes", "excludesrune":
		return "Must not contain " + param
	case "excludesall":
		return "Must not contain any characters from " + param
	case "fieldcontains":
		return "Must contain the value of " + param
	case "fieldexcludes":
		return "Must not contain the value of " + param
	case "startswith":
		return "Must start with " + param
	case "endswith":
		return "Must end with " + param
	case "startsnotwith":
		return "Must not start with " + param
	case "endsnotwith":
		return "Must not end with " + param
	case "oneof", "oneofci":
		return "Must be one of: " + param
	case "noneof", "noneofci":
		return "Must not be one of: " + param
	case "unique":
		return "Values must be unique"
	case "datetime":
		return "Must match the date and time format " + param
	case "postcode_iso3166_alpha2":
		return "Must be a valid postal code for " + param
	case "postcode_iso3166_alpha2_field":
		return "Must be a valid postal code for the country in " + param
	case "alpha":
		return "Must contain letters only"
	case "alphaspace":
		return "Must contain letters and spaces only"
	case "alphanum":
		return "Must contain letters and numbers only"
	case "alphanumspace":
		return "Must contain letters, numbers and spaces only"
	case "alphaunicode":
		return "Must contain Unicode letters only"
	case "alphanumunicode":
		return "Must contain Unicode letters and numbers only"
	case "ascii":
		return "Must contain ASCII characters only"
	case "printascii":
		return "Must contain printable ASCII characters only"
	case "multibyte":
		return "Must contain at least one multibyte character"
	case "boolean":
		return "Must be a boolean"
	case "numeric":
		return "Must be a numeric value"
	case "number":
		return "Must be a number"
	case "hexadecimal":
		return "Must be a hexadecimal value"
	case "email":
		return "Must be an email address"
	case "e164":
		return "Must be a phone number in E.164 format"
	case "url":
		return "Must be a URL"
	case "http_url":
		return "Must be an HTTP or HTTPS URL"
	case "https_url":
		return "Must be an HTTPS URL"
	case "uri":
		return "Must be a URI"
	case "origin":
		return "Must be an origin"
	case "urn_rfc8141":
		return "Must be an RFC 8141 URN"
	case "urn_rfc2141":
		return "Must be an RFC 2141 URN"
	case "file":
		return "Must be an existing file"
	case "filepath":
		return "Must be a file path"
	case "dir":
		return "Must be an existing directory"
	case "dirpath":
		return "Must be a directory path"
	case "image":
		return "Must be an image file"
	case "mimetype":
		return "Must be a MIME type"
	case "iscolor":
		return "Must be a color"
	case "hexcolor":
		return "Must be a hexadecimal color"
	case "rgb":
		return "Must be an RGB color"
	case "rgba":
		return "Must be an RGBA color"
	case "hsl":
		return "Must be an HSL color"
	case "hsla":
		return "Must be an HSLA color"
	case "cmyk":
		return "Must be a CMYK color"
	case "base32":
		return "Must be a base32 encoded value"
	case "base64":
		return "Must be a base64 encoded value"
	case "base64url":
		return "Must be a base64 URL encoded value"
	case "base64rawurl":
		return "Must be a raw base64 URL encoded value"
	case "isbn":
		return "Must be an ISBN"
	case "isbn10":
		return "Must be an ISBN-10"
	case "isbn13":
		return "Must be an ISBN-13"
	case "issn":
		return "Must be an ISSN"
	case "eth_addr":
		return "Must be an Ethereum address"
	case "eth_addr_checksum":
		return "Must be a checksummed Ethereum address"
	case "btc_addr":
		return "Must be a Bitcoin address"
	case "btc_addr_bech32":
		return "Must be a Bitcoin Bech32 address"
	case "ulid":
		return "Must be a ULID"
	case "datauri":
		return "Must be a data URI"
	case "latitude":
		return "Must be a latitude"
	case "longitude":
		return "Must be a longitude"
	case "ssn":
		return "Must be a US Social Security number"
	case "ip":
		return "Must be an IP address"
	case "ipv4":
		return "Must be an IPv4 address"
	case "ipv6":
		return "Must be an IPv6 address"
	case "cidr":
		return "Must be a CIDR address"
	case "cidrv4":
		return "Must be an IPv4 CIDR address"
	case "cidrv6":
		return "Must be an IPv6 CIDR address"
	case "tcp_addr":
		return "Must be a resolvable TCP address"
	case "tcp4_addr":
		return "Must be a resolvable IPv4 TCP address"
	case "tcp6_addr":
		return "Must be a resolvable IPv6 TCP address"
	case "udp_addr":
		return "Must be a resolvable UDP address"
	case "udp4_addr":
		return "Must be a resolvable IPv4 UDP address"
	case "udp6_addr":
		return "Must be a resolvable IPv6 UDP address"
	case "ip_addr":
		return "Must be a resolvable IP address"
	case "ip4_addr":
		return "Must be a resolvable IPv4 address"
	case "ip6_addr":
		return "Must be a resolvable IPv6 address"
	case "unix_addr":
		return "Must be a resolvable Unix address"
	case "uds_exists":
		return "Must be an existing Unix domain socket"
	case "mac":
		return "Must be a MAC address"
	case "hostname":
		return "Must be a hostname"
	case "hostname_rfc1123":
		return "Must be an RFC 1123 hostname"
	case "hostname_label":
		return "Must be a hostname label"
	case "fqdn":
		return "Must be a fully qualified domain name"
	case "hostname_port":
		return "Must be a hostname and port"
	case "port":
		return "Must be a port number"
	case "html":
		return "Must be HTML"
	case "html_encoded":
		return "Must be HTML encoded text"
	case "url_encoded":
		return "Must be URL encoded text"
	case "json":
		return "Must be JSON"
	case "jwt":
		return "Must be a JWT"
	case "lowercase":
		return "Must be lowercase"
	case "uppercase":
		return "Must be uppercase"
	case "timezone":
		return "Must be a time zone"
	case "iso3166_1_alpha2":
		return "Must be an ISO 3166-1 alpha-2 country code"
	case "iso3166_1_alpha3":
		return "Must be an ISO 3166-1 alpha-3 country code"
	case "iso3166_1_alpha_numeric":
		return "Must be an ISO 3166-1 numeric country code"
	case "iso3166_1_alpha2_eu":
		return "Must be an EU ISO 3166-1 alpha-2 country code"
	case "iso3166_1_alpha3_eu":
		return "Must be an EU ISO 3166-1 alpha-3 country code"
	case "iso3166_1_alpha_numeric_eu":
		return "Must be an EU ISO 3166-1 numeric country code"
	case "country_code":
		return "Must be a country code"
	case "eu_country_code":
		return "Must be an EU country code"
	case "iso3166_2":
		return "Must be an ISO 3166-2 subdivision code"
	case "iso4217":
		return "Must be an ISO 4217 currency code"
	case "iso4217_numeric":
		return "Must be an ISO 4217 numeric currency code"
	case "bcp47_language_tag":
		return "Must be a BCP 47 language tag"
	case "bcp47_strict_language_tag":
		return "Must be a valid BCP 47 language tag"
	case "bic_iso_9362_2014":
		return "Must be an ISO 9362:2014 BIC"
	case "bic":
		return "Must be a BIC"
	case "semver":
		return "Must be a semantic version"
	case "dns_rfc1035_label":
		return "Must be an RFC 1035 DNS label"
	case "credit_card":
		return "Must be a credit card number"
	case "cve":
		return "Must be a CVE identifier"
	case "luhn_checksum":
		return "Must be a valid Luhn checksum"
	case "mongodb":
		return "Must be a MongoDB object ID"
	case "mongodb_connection_string":
		return "Must be a MongoDB connection string"
	case "cron":
		return "Must be a cron expression"
	case "spicedb":
		return "Must be a SpiceDB identifier"
	case "ein":
		return "Must be a US employer identification number"
	case "duration":
		return "Must be a duration"
	case "validateFn":
		return "Must be valid"
	case "uuid":
		return "Must be a valid UUID"
	case "uuid3":
		return "Must be a valid UUID3"
	case "uuid4":
		return "Must be a valid UUID4"
	case "uuid5":
		return "Must be a valid UUID5"
	case "uuid7":
		return "Must be a valid UUID7"
	case "uuid_rfc4122":
		return "Must be a valid UUID RFC4122"
	case "uuid3_rfc4122":
		return "Must be a valid UUID3 RFC4122"
	case "uuid4_rfc4122":
		return "Must be a valid UUID4 RFC4122"
	case "uuid5_rfc4122":
		return "Must be a valid UUID5 RFC4122"
	case "md4":
		return "Must be a valid MD4 hash"
	case "md5":
		return "Must be a valid MD5 hash"
	case "sha256":
		return "Must be a valid SHA256 hash"
	case "sha384":
		return "Must be a valid SHA384 hash"
	case "sha512":
		return "Must be a valid SHA512 hash"
	case "ripemd128":
		return "Must be a valid RIPEMD128 hash"
	case "ripemd160":
		return "Must be a valid RIPEMD160 hash"
	case "tiger128":
		return "Must be a valid TIGER128 hash"
	case "tiger160":
		return "Must be a valid TIGER160 hash"
	case "tiger192":
		return "Must be a valid TIGER192 hash"
	default:
		return tag
	}
}
