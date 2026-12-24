package nlp

import "testing"

func TestNormalizePersian(t *testing.T) {
	in := "  فايرفا\u0643س را   در درایو ۲ نصب كن "
	got := Normalize(in)
	if got != "فایرفاکس را در درایو 2 نصب کن" {
		t.Fatalf("unexpected normalization: %q", got)
	}
}

func TestClassifyCanonicalBilingualRequests(t *testing.T) {
	cases := []struct {
		input      string
		wantAction string
		wantParamK string
		wantParamV string
		wantAmbig  bool
	}{
		{"فایرفاکس را نصب کن", "pkg.install", "package", "firefox", false},
		{"Install firefox please", "pkg.install", "package", "firefox", false},
		{"فایل file.txt را در درایو D پیدا کن", "file.find", "pattern", "file.txt", false},
		{"Find report.pdf in drive D", "file.find", "drive_hint", "D", false},
		{"فضای اشغال‌شده دیسک را بررسی کن", "disk.usage", "", "", false},
		{"Check disk usage", "disk.usage", "", "", false},
		{"مشکلات اتصال وای‌فای را بررسی کن", "net.wifi.diagnose", "", "", false},
		{"Diagnose wifi issues", "net.wifi.diagnose", "", "", false},
		{"اطلاعات سخت‌افزاری سیستم را نمایش بده", "sys.hardware.info", "", "", false},
		{"Show hardware info", "sys.hardware.info", "", "", false},
		{"این خطای ترمینال را تحلیل کن: error: unable to lock database", "log.error.analyze", "", "", false},
		{"نرم‌افزارهای غیرضروری را شناسایی کن", "pkg.unused.detect", "", "", false},
		{"List orphan packages", "pkg.unused.detect", "", "", false},
		{"وضعیت سرویس NetworkManager چیه", "service.status", "service", "NetworkManager", false},
		{"سرویس sshd را ریستارت کن", "service.restart", "service", "sshd", false},
		{"یه چیزی نصب کن", "pkg.install", "", "", true},
		{"install it", "pkg.install", "", "", true},
		{"فایل را پیدا کن", "file.find", "", "", true},
	}

	for _, tc := range cases {
		res := Classify(tc.input)
		if res.ActionID != tc.wantAction {
			t.Errorf("Classify(%q): action=%q want %q", tc.input, res.ActionID, tc.wantAction)
		}
		if res.Ambiguous != tc.wantAmbig {
			t.Errorf("Classify(%q): ambiguous=%v want %v", tc.input, res.Ambiguous, tc.wantAmbig)
		}
		if tc.wantParamK != "" && res.Params[tc.wantParamK] != tc.wantParamV {
			t.Errorf("Classify(%q): param[%s]=%q want %q", tc.input, tc.wantParamK, res.Params[tc.wantParamK], tc.wantParamV)
		}
	}
}

func BenchmarkClassifyFastPath(b *testing.B) {
	queries := []string{
		"فایرفاکس را نصب کن",
		"فضای اشغال‌شده دیسک را بررسی کن",
		"Find file.txt in drive D",
		"مشکلات اتصال وای‌فای را بررسی کن",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Classify(queries[i%len(queries)])
	}
}
