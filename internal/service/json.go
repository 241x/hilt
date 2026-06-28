package service

import "github.com/241x/hilt/pkg/jsonfmt"

func JSONPrettyPrint(text string) (string, error) {
	extracted := jsonfmt.ExtractJSON(text)
	return jsonfmt.PrettyPrint(extracted)
}

func JSONMinify(text string) (string, error) {
	extracted := jsonfmt.ExtractJSON(text)
	return jsonfmt.Minify(extracted)
}

func JSONValidate(text string) bool {
	return jsonfmt.Validate(text)
}

func JSONEscape(s string) string {
	return jsonfmt.Escape(s)
}

func JSONUnescape(s string) (string, error) {
	return jsonfmt.Unescape(s)
}
