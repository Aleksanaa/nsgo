package driver

import "testing"

func TestCheckURL(t *testing.T) {
	accepted := []string{
		"https://example.com/a?b=c#d",
		"HTTPS://example.com/path",
		"http://localhost:8080",
		"Http://Example.com",
		"mailto:ada@example.com?subject=Hi%20there",
		"MAILTO:ada@example.com",
		"tel:+1-555-0100",
		"sms:+15550100",
		"maps://?q=Paris",
		"ms-settings:notifications",
		"lb://router/stock/700.HK",
	}
	for _, u := range accepted {
		if err := CheckURL(u); err != nil {
			t.Errorf("CheckURL(%q) = %v, want nil", u, err)
		}
	}

	long := "https://example.com/" + string(make([]byte, MaxURLLength))
	refused := []string{
		"",
		"example.com",
		"/relative/path",
		"#section",
		"//example.com/path",
		"javascript:alert(1)",
		"JavaScript:alert(1)",
		"vbscript:msgbox(1)",
		"data:text/html,<b>x</b>",
		"blob:https://example.com/1",
		"file:///etc/passwd",
		"FILE:///C:/Windows/win.ini",
		"about:blank",
		"asset:/logo.png",
		"search-ms:query=invoice&crumb=location:\\\\attacker.example\\share",
		"SEARCH-MS:query=x",
		"search:query=x",
		"ms-msdt:/id",
		"Ms-Msdt:/id",
		"ms-officecmd:ofv|u|https://attacker.example/a.docx",
		"MS-OFFICECMD:x",
		"https://exa mple.com",
		"https://example.com/\n",
		"https://example.com/\x00",
		"https:///path",
		"HTTP:///path",
		long,
	}
	for _, u := range refused {
		if CheckURL(u) == nil {
			t.Errorf("CheckURL(%.60q) = nil, want error", u)
		}
	}
}

func TestCheckLinkURL(t *testing.T) {
	accepted := []string{
		"https://nsgo.dev/docs",
		"HTTPS://NSGO.DEV/docs",
		"Http://example.com:8080/a?b=c",
		"http://localhost:3000",
		"mailto:ada@example.com",
		"MAILTO:ada@example.com?subject=Hi",
		"tel:+1-555-0100",
		"Tel:12345",
	}
	for _, u := range accepted {
		if err := CheckLinkURL(u); err != nil {
			t.Errorf("CheckLinkURL(%q) = %v, want nil", u, err)
		}
	}

	refused := []string{
		"",
		"/relative/path",
		"#anchor",
		"docs/page.md",
		"//example.com/path",
		"https:///missing-host",
		"HTTP:///missing-host",
		"https://exa mple.com",
		"search-ms:query=invoice&crumb=location:\\\\attacker.example\\share",
		"Search-Ms:query=x",
		"search:query=x",
		"ms-msdt:/id",
		"ms-officecmd:foo",
		"ms-settings:notifications",
		"smb://attacker.example/share/invoice.pdf",
		"SMB://attacker.example/share",
		"ftp://example.com/file",
		"slack://open",
		"maps://?q=Paris",
		"javascript:alert(1)",
		"JavaScript:alert(1)",
		"vbscript:x",
		"data:text/html,<script>alert(1)</script>",
		"file:///etc/passwd",
		"about:blank",
		"asset:/logo.png",
	}
	for _, u := range refused {
		if CheckLinkURL(u) == nil {
			t.Errorf("CheckLinkURL(%q) = nil, want error", u)
		}
	}

	// Extra schemes widen the allowlist case-insensitively and ignore trailing colons/whitespace.
	for _, tc := range []struct {
		url   string
		extra []string
		want  bool
	}{
		{"slack://channel?team=T1", []string{"slack"}, true},
		{"SLACK://channel?team=T1", []string{" Slack: "}, true},
		{"myapp://settings", []string{"myapp"}, true},
		{"other://settings", []string{"myapp"}, false},
		// Refused schemes stay refused even if listed in extra.
		{"javascript:alert(1)", []string{"javascript"}, false},
		{"file:///etc/passwd", []string{"file"}, false},
		{"search-ms:query=x", []string{"search-ms"}, false},
		{"ms-msdt:/id", []string{"ms-msdt"}, false},
		{"ms-officecmd:x", []string{"ms-officecmd"}, false},
	} {
		err := CheckLinkURL(tc.url, tc.extra...)
		if got := err == nil; got != tc.want {
			t.Errorf("CheckLinkURL(%q, %v) accepted=%v (err=%v), want %v", tc.url, tc.extra, got, err, tc.want)
		}
	}
}
