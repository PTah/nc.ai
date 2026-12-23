// Edited by nc.ai 0.8.7.7 on macbook 2026-10-16 22:51:13
// Edited by nc.ai 1.3.12 on new-admin-pc 2026-12-23 11:53:44
package redact

import (
	"strings"
	"testing"
)

func TestStringMasksSecrets(t *testing.T) {
	in := "Authorization: Basic dXNlcjpwYXNz\npassword=hunter2secret\nлогин: vasya83"
	out := String(in)
	if containsAny(out, "dXNlcjpwYXNz", "hunter2secret", "vasya83") {
		t.Fatalf("leaked secret: %s", out)
	}
	if !containsAny(out, "***") {
		t.Fatalf("expected mask, got %s", out)
	}
}

func TestStringLeavesNormalText(t *testing.T) {
	in := "func Routes() {}\nhello world"
	if String(in) != in {
		t.Fatalf("got %q", String(in))
	}
}

func TestDisplayMasksCommandSecrets(t *testing.T) {
	cases := []string{
		`$env:PASSWORD='[topsecret]'; $env:PYTHONIOENCODING='utf-8'`,
		`PASSWORD=secret123 python app.py`,
		`run --password hunter2 --user admin`,
		`prog /password:hunter2`,
		`{"command":"export пароль=секрет123"}`,
		`логин=вася пароль=секрет123`,
	}
	for _, in := range cases {
		out := Display(in)
		for _, leak := range []string{"[topsecret]", "secret123", "hunter2", "вася", "секрет123"} {
			if strings.Contains(out, leak) {
				t.Fatalf("Display leaked %q in %q", leak, out)
			}
		}
	}
}

func TestDisplayMasksJSONToolArgs(t *testing.T) {
	in := `{"host":"192.168.128.1","user":"trampuser","password":"[topsecret]","command":"uname -a"}`
	out := Display(in)
	for _, leak := range []string{"trampuser", "[topsecret]"} {
		if strings.Contains(out, leak) {
			t.Fatalf("Display leaked %q in %q", leak, out)
		}
	}
	if !strings.Contains(out, `"host":"192.168.128.1"`) {
		t.Fatalf("Display should keep non-secret host, got %q", out)
	}
}

func TestStringMasksURLCredsAndBasic(t *testing.T) {
	cases := map[string]string{
		"https://user:pass@example.com/repo":                        "https://***@example.com/repo",
		"git clone https://trampuser:secret@git.trampuser.ru/x.git": "git clone https://***@git.trampuser.ru/x.git",
		"Authorization: Basic dXNlcjpwYXNz":                         "Authorization: Basic ***",
	}
	for in, want := range cases {
		if got := String(in); got != want {
			t.Fatalf("String(%q) = %q, want %q", in, got, want)
		}
	}
	// scp-синтаксис без пароля не трогаем.
	if got := String("git@github.com:PTah/nc.ai.git"); got != "git@github.com:PTah/nc.ai.git" {
		t.Fatalf("scp URL changed: %q", got)
	}
}

func TestDisplayKeepsNormalText(t *testing.T) {
	for _, in := range []string{
		"func Routes() {}",
		"host=db.example.com",
		"url = https://example.com/x",
		"cd /users/foo && go test ./...",
		"### NOTE: something",
		"HEADERS: Content-Type",
	} {
		if got := Display(in); got != in {
			t.Fatalf("Display changed normal text: %q -> %q", in, got)
		}
	}
}

func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if n != "" && len(s) >= len(n) {
			for i := 0; i+len(n) <= len(s); i++ {
				if s[i:i+len(n)] == n {
					return true
				}
			}
		}
	}
	return false
}

// resetRemembered нужен тестам: список значений общий для процесса.
func resetRemembered() {
	rememberMu.Lock()
	defer rememberMu.Unlock()
	remembered = nil
	seenSecret = map[string]bool{}
}

func TestSecretsFromFreeFormMessage(t *testing.T) {
	got := Secrets("логин vasya83 и пароль hunter2secret, внеси его в файл logins")
	want := []string{"vasya83", "hunter2secret"}
	if len(got) != len(want) {
		t.Fatalf("Secrets = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Secrets = %v, want %v", got, want)
		}
	}
}

// Инцидент: хосты, IP и домены попадали в маску через свободные формы
// («логин zabbix.kalinamall.ru», пары «svc2/example.com (ip)»), и дальше ответ
// агента превращался в «на ***». Хост-идентификаторы секретами не считаем.
func TestSecretsKeepsHostsIPsDomains(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	for _, msg := range []string{
		"логин zabbix.kalinamall.ru и пароль hunter2secret",
		"service → svc2/example.com (10.0.0.1)",
		"проверь 192.168.160.117 и ext.kalinamall.ru",
	} {
		for _, v := range Secrets(msg) {
			if looksLikeHost(v) {
				t.Fatalf("Secrets(%q) вернул хост/домен %q", msg, v)
			}
		}
	}
}

// Имя сервера, совпадающее с логином («name=fifth … login=fifth»), не должно
// запоминаться как секрет — иначе в ответе агента «fifth» превращается в «***».
func TestRememberToolResultSkipsHostTaggedLogin(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	RememberToolResult("name=fifth type=exchange login=fifth host=192.168.160.42 os=Windows auth=password password=S3cr3t")

	for _, v := range remembered {
		if strings.EqualFold(v, "fifth") {
			t.Fatalf("имя сервера fifth запомнилось как секрет: %v", remembered)
		}
	}
	found := false
	for _, v := range remembered {
		if v == "S3cr3t" {
			found = true
		}
	}
	if !found {
		t.Fatalf("пароль S3cr3t не запомнился: %v", remembered)
	}
}

func TestSecretsIgnoresPlainRussian(t *testing.T) {
	if got := Secrets("внеси его в файл logins и добавь проверку бэкапов"); len(got) != 0 {
		t.Fatalf("в обычной фразе нет секретов, а нашли %v", got)
	}
}

// Значение, совпавшее с флагом или внутри другого слова, — это не секрет:
// маска не должна резать `--papasha-only` в `--***-only`.
func TestMaskRememberedKeepsTokenBoundaries(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	Remember("papasha")
	cases := map[string]string{
		"--papasha-only":      "--papasha-only",
		"mypapasha":           "mypapasha",
		"papasha-server":      "papasha-server",
		"|papasha|secret123|": "|***|secret123|",
		"connect papasha:22":  "connect ***:22",
	}
	for in, want := range cases {
		if got := Display(in); got != want {
			t.Fatalf("Display(%q)=%q, want %q", in, got, want)
		}
	}
}

// В память не должно попадать любое присваивание из сообщения: только
// секретные имена, $env:-формы и ALL_CAPS со «секретным» значением.
func TestSecretsSkipsNonSecretAssignments(t *testing.T) {
	for _, msg := range []string{
		`--copy-to=D:\Share`,
		"cwd=/tmp branch=master",
		"user Papasha",
		"login vasya83",
		"token=abc123",
		`$env:ZP='[1,2]'`,
	} {
		if got := Secrets(msg); len(got) != 0 {
			t.Fatalf("Secrets(%q)=%v, ожидалось пусто", msg, got)
		}
	}
	for in, want := range map[string]string{
		"password=hunter2": "hunter2",
		"username vasya83": "vasya83",
		"пароль hunter2":   "hunter2",
	} {
		got := Secrets(in)
		if len(got) != 1 || got[0] != want {
			t.Fatalf("Secrets(%q)=%v, want [%s]", in, got, want)
		}
	}
}

// Главное требование: то, что пользователь прислал в окне ввода, не должно
// появляться в переписке — даже если агент повторит значение без имени и флагов.
func TestDisplayHidesValuesFromUserMessage(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	msg := "логин vasya83 и пароль hunter2secret"
	Remember(Secrets(msg)...)

	if got := Display(msg); containsAny(got, "vasya83", "hunter2secret") {
		t.Fatalf("сообщение пользователя показано без маски: %q", got)
	}
	cmd := `printf '%s\n' "192.168.1.10|22|vasya83|hunter2secret|home gitea" > ~/CursorRules/local/logins`
	if got := Display(cmd); containsAny(got, "vasya83", "hunter2secret") {
		t.Fatalf("значения из окна ввода уехали в команду: %q", got)
	}
	// Модель по-прежнему получает оригинал: String не трогает запомненное.
	if got := String(cmd); !strings.Contains(got, "hunter2secret") {
		t.Fatalf("String не должен маскировать значения для модели: %q", got)
	}
}

func TestDisplayHidesJSONAndFlagValuesFromUserMessage(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	Remember(Secrets(`{"user":"vasya83","password":"hunter2secret"}`)...)
	Remember(Secrets("заходи с --password hunter2secret и логином vasya83")...)

	for _, in := range []string{
		"логин vasya83, пароль hunter2secret",
		`curl -u vasya83:hunter2secret http://host/`,
		"поля: vasya83 | hunter2secret",
	} {
		if got := Display(in); containsAny(got, "vasya83", "hunter2secret") {
			t.Fatalf("Display leaked в %q -> %q", in, got)
		}
	}
}

// Инцидент: маска резала обычные технические слова (Windows, docs, action,
// addr, status, incomplete), попавшие в память как «секрет». Теперь в маску
// попадают только логины и пароли.
func TestDisplayKeepsTechnicalWords(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	Secrets("доступ к Windows и ключ ssh, пароль от Wi-Fi смотри в docs/reports")
	RememberToolResult("| status | incomplete |\n| action | allow |\n| reply-dst-addr | 10.0.0.5 |\n| Брандмауэр | Windows |")
	RememberToolResult("dir=in action=allow protocol=icmpv4:8,any")

	for _, in := range []string{
		"Брандмауэр Windows → Дополнительные параметры",
		`netsh advfirewall firewall add rule name="Allow ICMPv4" protocol=icmpv4:8,any dir=in action=allow`,
		"docs/reports/2026-12-21-gate-lan-partial-connectivity.md",
		`status="incomplete" без MAC`,
		"reply-dst-addr=194.186.238.162",
		"Bearer abcdef123456 и sk-abcdefghij123456",
	} {
		if got := Display(in); got != in {
			t.Fatalf("Display(%q) = %q, должен остаться как есть", in, got)
		}
	}
}

// Инцидент: «login = strings.Trim(...)» в исходнике превращался в «login = ***».
// Ключи-логины с кодовым значением маскировать нельзя.
func TestStringKeepsCodeAssignments(t *testing.T) {
	in := "login = strings.Trim(strings.TrimSpace(login), trimValue)"
	if got := String(in); got != in {
		t.Fatalf("String mangles code: %q -> %q", in, got)
	}
	// Голый логин с обычным значением по-прежнему маскируется.
	if got := String("login = TrampUser"); strings.Contains(got, "TrampUser") {
		t.Fatalf("String leaked login: %q", got)
	}
}

// TSV-таблица с доступами (файл logins): пароль из колонки должен запоминаться
// и маскироваться в чате, даже если агент повторит его голым словом.
func TestRememberTSVPasswordMasksInDisplay(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	RememberToolResult("##Routers\n# name\tAddress\tssh_port\tlogin\tpassword\nbroker\t192.168.1.10\t22\ttrampuser\thunter2secret\n")

	for _, in := range []string{
		"Парольная аутентификация работает ([hunter2secret] на broker подтверждена)",
		"| trampuser | hunter2secret |",
	} {
		if got := Display(in); containsAny(got, "hunter2secret") {
			t.Fatalf("Display leaked TSV password: %q -> %q", in, got)
		}
	}
	// Имя хоста и адрес из таблицы — не секрет, их маскировать не должны.
	if got := Display("типы серверов (broker, rdgw)"); got != "типы серверов (broker, rdgw)" {
		t.Fatalf("Display over-masked host name: %q", got)
	}
	if got := Display("host=192.168.1.10"); got != "host=192.168.1.10" {
		t.Fatalf("Display over-masked address: %q", got)
	}
}

// Логин из TSV-колонки маскируется; типовые admin/root — нет.
func TestRememberTSVLoginColumn(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	RememberToolResult("##Servers\n# name\tlogin\tpassword\nsrv1\tadmin\tS3cret\n")
	if got := Display("логин admin"); got != "логин admin" {
		t.Fatalf("типовой логин admin не должен маскироваться: %q", got)
	}
	if got := Display("password = S3cret"); strings.Contains(got, "S3cret") {
		t.Fatalf("пароль из TSV должен маскироваться: %q", got)
	}
}

// read_file возвращает строки с номерами «N|…» — TSV-парсер должен это снимать.
func TestRememberTSVWithLineNumbers(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	content := "     1|##Routers\n     2|# name\tAddress\tlogin\tpassword\n     3|gate\t192.168.1.11\tTrampUser\tS3cret\n"
	RememberToolResult(content)
	if got := Display("[S3cret] на gate"); strings.Contains(got, "S3cret") {
		t.Fatalf("Display leaked password с номерами строк: %q", got)
	}
}
