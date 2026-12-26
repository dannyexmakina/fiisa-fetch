package main

const (
	MessageDuplicateFileName   = "more than one URL has the same file name"
	MessageInputEmpty          = "input has no URL"
	MessageInputInvalid        = "input must be the path of a YAML file or an array of requests"
	MessageInputMissing        = "input is missing"
	MessageInvalidMethod       = "method must be get or post"
	MessageInvalidOnError      = "onerror must be stop or skip"
	MessageInvalidResponse     = "response must be header or body"
	MessageInvalidTimeout      = "timeout must be a duration more than 0, for example 60s"
	MessageInvalidURL          = "the URL must start with http:// or https:// and have a host"
	MessageOutputMissing       = "output is missing"
	MessageUnsupportedEncoding = "the Content-Encoding of the response is not supported"
	MessageUnexpectedStatus    = "the server returned an unsuccessful status"
)

const (
	MessageNoFetchStep  = "no step uses the fetch subcommand"
	MessageNotFetchStep = "the step does not use the fetch subcommand"
)

const hintReportError = "Report this error to the fiisa-fetch developers."

const hintSetSubcommand = "Set `subcommand: fetch` in the step."

const hintShowUsage = "Run `fiisa-fetch --help` to show usage."

const rootShort = "Get the files at the URLs declared in a fiisa config file"

const runShort = "Run the steps that use the fetch subcommand"

const configUsage = "Use the config file at `path`"

const dirUsage = "Put the .fiisa directory in `path`"

const currentUsage = "UUIDv8 of the current step (set by fiisa)"

const previousUsage = "UUIDv8 of the previous step (set by fiisa)"

const cacheDirUsage = "Absolute path of the directory that contains the UUIDv8 directories (set by fiisa)"
