package email

import (
	"html/template"
	"strings"
	"testing"
)

// Only invoke the renderers. There is no SMTP client in these unit tests.
func TestVerificationRendering(t *testing.T) {
	tmpl, err := template.ParseFiles("../../configs/email-verification.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	code := "qa123456"
	for _, action := range []string{"register", "reset"} {
		b, err := makeTokenEmail(tmpl, &code, &action)
		if err != nil || !strings.Contains(string(b), code) {
			t.Errorf("unexpected %s template result", action)
		}
	}
}

func TestAccountRendering(t *testing.T) {
	tmpl, err := template.ParseFiles("../../configs/email-account.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	name, contest, account, pass := "甲 & 乙", "QA<测试>", "team001", "placeholder"
	b, err := makeTeamAccountEmail(tmpl, &name, &contest, &account, &pass)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"甲 &amp; 乙", "QA&lt;测试&gt;", account, pass} {
		if !strings.Contains(string(b), field) {
			t.Errorf("missing rendered field %s", field)
		}
	}
}

func TestRendererErrors(t *testing.T) {
	tmpl := template.Must(template.New("bad").Parse("{{.MissingField}}"))
	v := "register"
	if _, err := makeTokenEmail(tmpl, &v, &v); err == nil {
		t.Error("token rendering should fail")
	}
	if _, err := makeTeamAccountEmail(tmpl, &v, &v, &v, &v); err == nil {
		t.Error("account rendering should fail")
	}
}
