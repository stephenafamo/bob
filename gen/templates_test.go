package gen

import "testing"

func Test_enumValToIdentifier(t *testing.T) {
	tests := []struct {
		val      string
		expected string
	}{
		{"in_progress", "InProgress"},
		{"in-progress", "InProgress"},
		{"in progress", "InProgress"},
		{"IN_PROGRESS", "InProgress"},
		{"in___-__progress", "InProgress"},
		{" in progress ", "InProgress"},
		// This is OK, because enum values are prefixed with the type name, e.g. TaskStatus1InProgress
		{"1-in-progress", "1InProgress"},
		{"start < end", "StartU3CEnd"},
	}
	for _, tt := range tests {
		t.Run(tt.val, func(t *testing.T) {
			if actual := enumValToIdentifier(tt.val); actual != tt.expected {
				t.Errorf("enumValToIdentifier(%q) = %q; want %q", tt.val, actual, tt.expected)
			}
		})
	}
}

func Test_enumValToScreamingSnakeCase(t *testing.T) {
	tests := []struct {
		val      string
		expected string
	}{
		{"in_progress", "IN_PROGRESS"},
		{"in-progress", "IN_PROGRESS"},
		{"in progress", "IN_PROGRESS"},
		{"IN_PROGRESS", "IN_PROGRESS"},
		{"in___-__progress", "IN______PROGRESS"},
		{" in progress ", "_IN_PROGRESS_"},
		{"1-in-progress", "1_IN_PROGRESS"},
		{"start < end", "START_U3c_END"},
	}
	for _, tt := range tests {
		t.Run(tt.val, func(t *testing.T) {
			if actual := enumValToScreamingSnakeCase(tt.val); actual != tt.expected {
				t.Errorf("enumValToScreamingSnakeCase(%q) = %q; want %q", tt.val, actual, tt.expected)
			}
		})
	}
}

func Test_columnTagName(t *testing.T) {
	columnTagName := templateFunctions["columnTagName"].(func(string, string, string) string)
	tests := []struct {
		casing   string
		name     string
		alias    string
		expected string
	}{
		{"snake", "acronym_http", "AcronymHTTP", "acronym_http"},
		{"camel", "acronym_id", "AcronymID", "acronymID"},
		{"camel", "acronym_http", "AcronymHTTP", "acronymHTTP"},
		{"lower_camel", "acronym_id", "AcronymID", "acronymId"},
		{"lower_camel", "acronym_http", "AcronymHTTP", "acronymHttp"},
		{"lower_camel", "acronym_url", "AcronymURL", "acronymUrl"},
		{"lower_camel", "acronym_dns", "AcronymDNS", "acronymDns"},
		{"lower_camel", "userID", "UserID", "userId"},
		{"lower_camel", "APIKey", "APIKey", "apiKey"},
		{"lower_camel", "URLValue", "URLValue", "urlValue"},
		{"lower_camel", "XMLHttpRequest", "XMLHTTPRequest", "xmlHttpRequest"},
		{"title", "acronym_http", "AcronymHTTP", "AcronymHTTP"},
		{"alias", "acronym_http", "AcronymHTTP", "AcronymHTTP"},
	}
	for _, tt := range tests {
		t.Run(tt.casing+"/"+tt.name, func(t *testing.T) {
			if actual := columnTagName(tt.casing, tt.name, tt.alias); actual != tt.expected {
				t.Errorf("columnTagName(%q, %q, %q) = %q; want %q", tt.casing, tt.name, tt.alias, actual, tt.expected)
			}
		})
	}
}
