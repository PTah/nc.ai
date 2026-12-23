// Edited by nc.ai 0.8.7.7 on macbook 2026-10-16 22:50:49
// Edited by nc.ai 1.3.10 on new-admin-pc 2026-12-21 17:20:35
package redact

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

// credKeyAlt — имена полей, где лежат логин или пароль (EN + RU в падежах).
// Маска — только для логинов и паролей: токены, ключи API, статусы и обычные
// слова остаются видны как есть.
const credKeyAlt = `password|passwd|passphrase|pwd|login|username|user|парол\pL*|логин\pL*|пользовател\pL*`

var (
	// urlCredRe masks credentials embedded in URLs: scheme://user:pass@host.
	urlCredRe = regexp.MustCompile(`(?i)([a-z][a-z0-9+.\-]*://)([^\s/@]+)@`)
	// basicRe masks Authorization: Basic <base64>.
	basicRe = regexp.MustCompile(`(?i)(authorization:\s*basic\s+)[a-z0-9+/=]{6,}`)
	// keyEqRe masks login/password assignments: password=…, логин: …
	keyEqRe = regexp.MustCompile(`(?i)(` + credKeyAlt + `)(["']?\s*[:=]\s*["']?)([^\s"'\\]{6,})`)
)

// loginNameRe — ключи-логины (не пароли): значение под ними маскируем только
// когда оно похоже на настоящий логин, а не на код («login = strings.Trim(...)»).
var (
	loginNameRe = regexp.MustCompile(`(?i)^(?:login|username|user|логин\pL*|пользовател\pL*)$`)
	// codeValueRe — значение с кодом (скобки/фигурные скобки/точка с запятой).
	codeValueRe = regexp.MustCompile(`[(){}[\];]`)
)

// String masks logins and passwords that must not leak into LLM context, logs, or UI.
func String(s string) string {
	if s == "" {
		return s
	}
	out := urlCredRe.ReplaceAllString(s, "${1}***@")
	out = basicRe.ReplaceAllString(out, "${1}***")
	out = keyEqRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := keyEqRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		name, op, val := sub[1], sub[2], sub[3]
		if loginNameRe.MatchString(name) && !bareCredValue(val) {
			return m // «login = strings.Trim(...)» — код, а не кред
		}
		return name + op + "***"
	})
	return out
}

// bareCredValue — значение без кода: «vasya83» — да, «strings.Trim(...)» — нет.
func bareCredValue(v string) bool {
	return !codeValueRe.MatchString(v)
}

// LooksSecret reports whether s likely contains a login or password worth masking.
func LooksSecret(s string) bool {
	l := strings.ToLower(s)
	if strings.Contains(l, "authorization:") && strings.Contains(l, "basic") {
		return true
	}
	if strings.Contains(l, "://") {
		if i := strings.Index(l, "://"); i >= 0 {
			rest := l[i+3:]
			if at := strings.Index(rest, "@"); at >= 0 {
				if slash := strings.Index(rest, "/"); slash < 0 || at < slash {
					return true
				}
			}
		}
	}
	return false
}

var (
	// envAssignRe matches NAME=value / NAME: value, including $env:NAME and $NAME.
	envAssignRe = regexp.MustCompile(`(?i)((?:\$env:|\$)?[\pL_][\pL0-9_]*)(\s*[:=]\s*)("[^"\n]*"|'[^'\n]*'|[^\s;&|(){}]{1,})`)
	// jsonKeyRe matches "key": value pairs in JSON tool arguments whose key names
	// a login or a password (e.g. {"password": "…"}).
	jsonKeyRe = regexp.MustCompile(`(?i)("[^"\n]*?(?:` + credKeyAlt + `)[^"\n]*?")(\s*:\s*)("(?:[^"\\\n]|\\.)*"|[^\s,;}]+)`)
	// credNameRe matches assignment keys that hold a login or a password.
	credNameRe = regexp.MustCompile(`(?i)(` + credKeyAlt + `)`)
	// flagAssignRe matches CLI flags like --password x, -p=x, /password:x.
	flagAssignRe = regexp.MustCompile(`(?i)((?:--?|/)(?:` + credKeyAlt + `))(\s+|[:=]\s*)("[^"\n]*"|'[^'\n]*'|[^\s;&|(){}]{2,})`)
)

var (
	// ipv4Re — IP-адрес на строке: сильный признак, что рядом стоит «логин/пароль»,
	// а не путь вида docs/TZ.md.
	ipv4Re = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
	// credLineTriggerRe — явные слова про доступы на строке.
	credLineTriggerRe = regexp.MustCompile(`(?i)доступ\pL*|логин\pL*|парол\pL*|креды|credentials?|passw(?:or)?d`)
	// uiCredRe — «UI логин/пароль» из веб-панели.
	uiCredRe = regexp.MustCompile(`(?i)\bUI\s+[\x60'"]?([^\s/\x60'"]{3,})[\x60'"]?\s*/\s*[\x60'"]?([^\s,;()/\x60'"]{3,})`)
	// credPairRe — «логин/пароль»: логин начинается с буквы, пароль — 3+ символа.
	// Применяем только на «кредитных» строках (IP или явный триггер), чтобы не
	// резать обычные пути.
	credPairRe = regexp.MustCompile(`[\x60'"]?\b([A-Za-z][A-Za-z0-9_.\-]{2,})[\x60'"]?\s*/\s*[\x60'"]?([^\s,;:()/\x60'"]{3,})`)
	// fileExtRe — пароль не оканчивается на расширение файла (docs/TZ.md).
	fileExtRe = regexp.MustCompile(`(?i)\.(md|go|ts|tsx|js|jsx|json|yml|yaml|txt|png|jpe?g|gif|svg|css|scss|html?|sh|bash|py|exe|zip|tar|gz|log|conf|cfg|toml|ini|xml|csv|pdf|db|sql|lock)$`)
	// hostTagRe — явная метка идентификатора (не секрет): name=, host=, hostname=,
	// server=, node=… Значение из такой метки в маску не попадает: сервер часто
	// зовут так же, как его логин («name=fifth … login=fifth»), и тогда имя сервера
	// в ответе агента превращалось в «***».
	hostTagRe = regexp.MustCompile(`(?i)\b(?:name|hostname|host|servername|server|node|fqdn|dns)\b\s*["']?\s*[:=]\s*["']?([A-Za-z0-9_.\-]+)`)
)

// stopCredValue — слова, которые не являются ни логином, ни паролем: типовые
// логины (Admin) и техно-слова, похожие на пару «a/b».
var stopCredValue = map[string]bool{
	"admin": true, "user": true, "root": true, "guest": true, "test": true,
	"demo": true, "operator": true, "readonly": true, "login": true, "username": true,
	"docs": true, "src": true, "app": true, "bin": true, "etc": true, "tmp": true,
	"var": true, "usr": true, "home": true, "config": true, "main": true, "master": true,
	"http": true, "https": true, "www": true, "ftp": true, "file": true, "files": true,
	"path": true, "name": true, "true": true, "false": true, "null": true, "none": true,
	"status": true, "running": true, "exited": true, "created": true,
}

// minSecretLen — минимальная длина значения, которое запоминаем из сообщения
// пользователя (короче — это уже не пароль, а «да/нет/ок»).
const minSecretLen = 4

var (
	rememberMu sync.RWMutex
	// remembered — значения, пришедшие от пользователя в этом запуске: логины,
	// пароли, токены. Их нельзя показывать в переписке, даже если агент повторит
	// их без имени, кавычек и флагов — например в поле «|логин|пароль|» внутри
	// команды (инцидент 16.10.2026: пароль уехал в чат именно так).
	remembered []string
	seenSecret = map[string]bool{}

	// userValueRe — слова, после которых идёт значение: «логин X», «пароль Y».
	// Голые user/login/pass здесь не участвуют: в обычной фразе это слишком
	// общие слова, и в память уезжало всё подряд («user note», «--login-only»).
	userValueRe = regexp.MustCompile(`(?i)^(?:логин\pL*|парол\pL*|username|password\pL*|passwd|passphrase|pwd)$`)
	// valueStopRe — слова-ключи, которые не могут быть значением («внеси его в
	// файл logins»): триггеры из userValueRe плюс голые user/login/pass, которые
	// из триггеров убраны, но значением всё равно не являются.
	valueStopRe = regexp.MustCompile(`(?i)^(?:логин\pL*|парол\pL*|токен\pL*|ключ\pL*|доступ\pL*|креды|login\pL*|logins|username|user|password\pL*|passwd|passphrase|pass|pwd|token|secret|apikey|api[_-]?key|credential\pL*)$`)
	// connectorRe — связки и предлоги, которые значением не являются.
	connectorRe = regexp.MustCompile(`(?i)^(?:и|или|and|or|же|то|это|там|туда|сюда|на|в|для|same|же)$`)
	// cyrillicRe — токены с кириллицей не запоминаем: это слова инструкции.
	cyrillicRe = regexp.MustCompile(`\p{Cyrillic}`)
	// trimValue — что срезаем с краёв значения (кавычки и знаки конца фразы).
	trimValue = `"'\` + "`" + `.,;:!?`
)

// Remember запоминает значения из окна ввода. Вызывается на сообщение
// пользователя: дальше Display скрывает их в отображаемом тексте, логах и
// транскрипте, а модель по-прежнему получает оригинал (String не трогаем).
func Remember(values ...string) {
	rememberMu.Lock()
	defer rememberMu.Unlock()
	for _, v := range values {
		v = strings.Trim(strings.TrimSpace(v), trimValue)
		if len([]rune(v)) < minSecretLen || seenSecret[v] {
			continue
		}
		seenSecret[v] = true
		remembered = append(remembered, v)
	}
}

// Secrets вытаскивает из сообщения пользователя логины и пароли, которые стоит
// скрыть: по явным шаблонам (JSON-ключи, NAME=value, --флаги, URL), затем по
// свободной форме «логин X, пароль Y» и парам «логин/пароль» в кредитных строках.
func Secrets(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	hosts := hostTagValues(s)
	var out []string
	add := func(v string) {
		appendOut := func(p string) {
			p = strings.Trim(strings.TrimSpace(p), trimValue)
			if len([]rune(p)) < minSecretLen || cyrillicRe.MatchString(p) || hosts[strings.ToLower(p)] {
				return
			}
			for _, have := range out {
				if have == p {
					return
				}
			}
			out = append(out, p)
		}
		appendOut(v)
		for _, p := range splitCredParts(v) {
			appendOut(p)
		}
	}
	for _, re := range []*regexp.Regexp{jsonKeyRe, flagAssignRe} {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if len(m) > 3 {
				add(strings.Trim(m[3], `"'`))
			}
		}
	}
	// NAME=value запоминаем только когда имя похоже на секрет: иначе в память
	// попадало любое присваивание из сообщения (--copy-to=D:\Share, cwd=/tmp)
	// и потом вырезалось звёздочками в командах и прозе.
	for _, m := range envAssignRe.FindAllStringSubmatch(s, -1) {
		if len(m) > 3 && isSecretAssignment(m[1]) {
			add(strings.Trim(m[3], `"'`))
		}
	}
	for _, m := range urlCredRe.FindAllStringSubmatch(s, -1) {
		add(m[2])
	}
	fields := strings.Fields(s)
	for i, f := range fields {
		if !userValueRe.MatchString(strings.Trim(f, trimValue)) {
			continue
		}
		taken := 0
		for j := i + 1; j < len(fields) && taken < 3; j++ {
			cand := strings.Trim(fields[j], trimValue)
			if cand == "" || cyrillicRe.MatchString(cand) || connectorRe.MatchString(cand) {
				continue
			}
			if valueStopRe.MatchString(cand) || !rememberableLogin(cand) {
				// «logins» — не значение; обычные слова (Windows, docs, status) тоже:
				// в маску попадают только логины и пароли.
				continue
			}
			add(fields[j])
			taken++
		}
	}
	// Свободные формы вроде «service → user/pass (ip)» и «UI user/pass»:
	// строки с IP или явным словом про доступы.
	for _, line := range strings.Split(s, "\n") {
		for _, v := range credLineParts(line) {
			add(v)
		}
	}
	return out
}

// splitCredParts разбивает значение на части по разделителям пар «логин/пароль»
// и pipe-полей: «login/pass» → [«login», «pass»]. Так агент,
// повторивший значение в другом виде (с бэктиками, стрелками, пробелами),
// всё равно будет замаскирован по частям.
func splitCredParts(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool {
		switch r {
		case '/', '|', '→':
			return true
		}
		return false
	})
}

// looksLikeFile reports whether s ends with a file extension — такой «пароль»
// (docs/TZ.md) секретом не является.
func looksLikeFile(s string) bool {
	s = strings.TrimRight(strings.TrimSpace(s), trimValue)
	return fileExtRe.MatchString(s)
}

// looksLikeHost сообщает, что значение — IP, домен/хостнейм или URL, а не
// логин/пароль. Такие идентификаторы в маску не попадают: иначе «192.168.160.117»
// и «zabbix.kalinamall.ru» из вывода агента превращали переписку в сплошные
// звёздочки, и было непонятно, о чём идёт речь.
func looksLikeHost(s string) bool {
	if ipv4Re.MatchString(s) {
		return true
	}
	return strings.Contains(s, ".") || strings.Contains(s, "://")
}

// hostTagValues собирает значения, помеченные как идентификаторы (name=, host=,
// hostname=…). Это имена серверов/узлов, а не секреты: их не запоминаем, чтобы
// не маскировать в ответе агента. IP пропускаем — их и так нигде не храним.
func hostTagValues(s string) map[string]bool {
	out := map[string]bool{}
	for _, m := range hostTagRe.FindAllStringSubmatch(s, -1) {
		v := strings.Trim(strings.TrimSpace(m[1]), trimValue)
		if v == "" || ipv4Re.MatchString(v) {
			continue
		}
		out[strings.ToLower(v)] = true
	}
	return out
}

// rememberableLogin решает, стоит ли прятать логин. Типовые (Admin/user) и
// короткие обычные слова (deploy) не трогаем; личные логины — длинные или с
// цифрой/символом — прячем. Хосты/IP/домены логином не считаем.
func rememberableLogin(s string) bool {
	if stopCredValue[strings.ToLower(s)] || cyrillicRe.MatchString(s) || looksLikeHost(s) {
		return false
	}
	if len([]rune(s)) < minSecretLen {
		return false
	}
	if len([]rune(s)) >= 8 {
		return true
	}
	return looksSecretishValue(s)
}

// credLineParts вытаскивает креды из одной строки свободной формы:
// «service → user/pass (ip)», «UI user/pass», «логин/пароль». Срабатывает
// только на «кредитных» строках (IP или явный триггер) — чтобы не резать пути.
func credLineParts(line string) []string {
	if strings.TrimSpace(line) == "" {
		return nil
	}
	var out []string
	addPair := func(login, pass string) {
		login = strings.Trim(strings.TrimSpace(login), trimValue)
		pass = strings.Trim(strings.TrimSpace(pass), trimValue)
		if login == "" || pass == "" {
			return
		}
		if ipv4Re.MatchString(login) || ipv4Re.MatchString(pass) || looksLikeFile(pass) || looksLikeFile(login) {
			return
		}
		lp, pp := strings.ToLower(login), strings.ToLower(pass)
		if stopCredValue[lp] && stopCredValue[pp] {
			return
		}
		// Пара — креды, только если хотя бы одна часть похожа на пароль
		// (цифра/символ): client/server и docs/TZ.md так отсекаются.
		if !looksSecretishValue(login) && !looksSecretishValue(pass) {
			return
		}
		if rememberableLogin(login) {
			out = append(out, login)
		}
		if !stopCredValue[pp] && !looksLikeHost(pass) && len([]rune(pass)) >= minSecretLen && !cyrillicRe.MatchString(pass) {
			out = append(out, pass)
		}
	}
	// «UI логин/пароль» — явный вход в панель, срабатывает всегда.
	for _, m := range uiCredRe.FindAllStringSubmatch(line, -1) {
		addPair(m[1], m[2])
	}
	if !ipv4Re.MatchString(line) && !credLineTriggerRe.MatchString(line) {
		return out
	}
	for _, m := range credPairRe.FindAllStringSubmatch(line, -1) {
		addPair(m[1], m[2])
	}
	return out
}

// rememberCredLine запоминает креды из свободной строки (файл/вывод команды).
func rememberCredLine(line string, hosts map[string]bool) {
	for _, v := range credLineParts(line) {
		rememberOne(v, hosts)
	}
}

// rememberOne запоминает одно значение, если оно достаточно длинное и не
// кириллица (кириллицу не трогаем — это слова инструкции, а не секрет).
// Значения из hosts — имена серверов/узлов — не запоминаем.
func rememberOne(v string, hosts map[string]bool) {
	v = strings.Trim(strings.TrimSpace(v), trimValue)
	if len([]rune(v)) < minSecretLen || cyrillicRe.MatchString(v) || (hosts != nil && hosts[strings.ToLower(v)]) {
		return
	}
	Remember(v)
}

func rememberParts(v string, hosts map[string]bool) {
	v = strings.Trim(strings.TrimSpace(v), trimValue)
	rememberOne(v, hosts)
	for _, p := range splitCredParts(v) {
		rememberOne(p, hosts)
	}
}

// RememberToolResult — аналог Remember для вывода инструментов (файлы, команды).
// Агент часто читает креды из файла или вывода команды; эти значения не должны
// повториться в его ответе. Вызывается на каждый tool result до redact.String.
// Модель по-прежнему видит оригинал, а Display маскирует эти значения в чате.
func RememberToolResult(s string) {
	if strings.TrimSpace(s) == "" {
		return
	}
	hosts := hostTagValues(s)
	rememberTSVColumns(s)
	for _, re := range []*regexp.Regexp{jsonKeyRe, flagAssignRe} {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if len(m) > 3 {
				rememberParts(m[3], hosts)
			}
		}
	}
	for _, m := range envAssignRe.FindAllStringSubmatch(s, -1) {
		if len(m) > 3 && isSecretAssignment(m[1]) {
			rememberParts(m[3], hosts)
		}
	}
	for _, m := range urlCredRe.FindAllStringSubmatch(s, -1) {
		rememberParts(m[2], hosts)
	}
	for _, line := range strings.Split(s, "\n") {
		rememberCredLine(line, hosts)
	}
}

// credColumnRe / loginColumnRe — имена колонок TSV-таблицы с доступами
// (файл logins: name / Address / ssh_port / login / password).
var (
	credColumnRe  = regexp.MustCompile(`(?i)^(?:login|username|password|passwd|pwd|pass|логин|парол\pL*)$`)
	loginColumnRe = regexp.MustCompile(`(?i)^(?:login|username|логин)$`)
	// lineNoRe — префикс «N|…», которым read_file нумерует строки.
	lineNoRe = regexp.MustCompile(`^\s*\d+\|`)
)

// rememberTSVColumns запоминает логины и пароли из таблицы с заголовком
// (файл logins): секция «##…», строка «# name … login … password» называет
// колонки, дальше — строки значений. Раньше TSV-пароли не попадали в remembered,
// и повтор пароля в ответе агента утекал в чат без маски.
func rememberTSVColumns(content string) {
	var cols, loginCols []int
	sawSection := false
	reset := func() { cols, loginCols = nil, nil }
	for _, raw := range strings.Split(content, "\n") {
		raw = lineNoRe.ReplaceAllString(raw, "")
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "##") {
			sawSection = true
			reset() // новая секция — колонки другие
			continue
		}
		if sawSection && strings.HasPrefix(line, "#") {
			reset()
			hdr := splitCols(strings.TrimSpace(strings.TrimPrefix(line, "#")))
			for i, c := range hdr {
				name := strings.ToLower(strings.Trim(c, `"'`))
				switch {
				case loginColumnRe.MatchString(name):
					loginCols = append(loginCols, i)
					cols = append(cols, i)
				case credColumnRe.MatchString(name):
					cols = append(cols, i)
				}
			}
			continue
		}
		if len(cols) == 0 {
			continue
		}
		cells := splitCols(raw)
		if len(cells) < 2 {
			continue
		}
		for _, i := range cols {
			if i >= len(cells) {
				continue
			}
			v := strings.TrimSpace(cells[i])
			if v == "" || ipv4Re.MatchString(v) {
				continue // пусто или IP — не кред
			}
			if isLoginColumn(loginCols, i) {
				if rememberableLogin(v) {
					rememberOne(v, nil)
				}
			} else {
				rememberOne(v, nil)
			}
		}
	}
}

func isLoginColumn(loginCols []int, i int) bool {
	for _, c := range loginCols {
		if c == i {
			return true
		}
	}
	return false
}

// splitCols разбивает строку таблицы на колонки: по табам, иначе по пробелам.
func splitCols(s string) []string {
	if strings.Contains(s, "\t") {
		return strings.Split(s, "\t")
	}
	return strings.Fields(s)
}

// maskRemembered прячет запомненные значения: длинные раньше коротких, чтобы
// «пароль123» не превратился в «***123».
func maskRemembered(s string) string {
	rememberMu.RLock()
	vals := append([]string(nil), remembered...)
	rememberMu.RUnlock()
	if len(vals) == 0 {
		return s
	}
	sort.SliceStable(vals, func(i, j int) bool { return len(vals[i]) > len(vals[j]) })
	for _, v := range vals {
		if v != "" {
			s = replaceToken(s, v, "***")
		}
	}
	return s
}

// replaceToken заменяет вхождения v, которые не являются частью большего
// токена: в `|papatramp|pass|` и `login=papatramp` значение маскируется, а в
// `--papasha-only` и `mypapasha` — нет (там это другое слово, а не секрет).
func replaceToken(s, v, repl string) string {
	var b strings.Builder
	for {
		i := strings.Index(s, v)
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		end := i + len(v)
		if (i > 0 && tokenChar(s[i-1])) || (end < len(s) && tokenChar(s[end])) {
			b.WriteString(v)
		} else {
			b.WriteString(repl)
		}
		s = s[end:]
	}
}

// tokenChar сообщает, продолжает ли байт слово или составной токен: буква,
// цифра, подчёркивание или дефис (дефис — чтобы не резать --flag-only).
func tokenChar(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	case c == '_', c == '-':
		return true
	}
	return false
}

// Display is a stronger mask used only for what the user sees in the chat.
// Besides everything String hides, it also masks values of environment-style
// (ALL_CAPS / $env:) and credential-named assignments, plus secret CLI flags.
// The real values still run and still reach the model; only the transcript text
// is redacted, so secrets are usable but not shown.
func Display(s string) string {
	if s == "" {
		return s
	}
	out := String(s)
	out = jsonKeyRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := jsonKeyRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		return sub[1] + sub[2] + maskValue(sub[3])
	})
	out = envAssignRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := envAssignRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		name, op, val := sub[1], sub[2], sub[3]
		if isSecretAssignment(name) {
			return name + op + maskValue(val)
		}
		return m
	})
	out = flagAssignRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := flagAssignRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		return sub[1] + sub[2] + maskValue(sub[3])
	})
	// Значения из окна ввода прячем в любом виде — даже если агент повторил их
	// без имени, кавычек и флагов (см. Remember/Secrets).
	return maskRemembered(out)
}

// isSecretAssignment reports whether NAME=value holds a login or a password.
// Маска — только для логинов и паролей: токены, ключи API, ALL_CAPS-переменные
// и прочие присваивания остаются как есть.
func isSecretAssignment(name string) bool {
	return credNameRe.MatchString(name)
}

func maskValue(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return string(v[0]) + "***" + string(v[0])
	}
	return "***"
}

// looksSecretishValue reports whether a value assigned to an ALL_CAPS name looks
// like a credential rather than a plain word, so prose like "NOTE: something"
// is not mangled while "ZP=[topsecret]" still gets masked.
func looksSecretishValue(v string) bool {
	if len(v) < 4 {
		return false
	}
	for _, r := range v {
		if r >= '0' && r <= '9' {
			return true
		}
		switch r {
		case '[', ']', '{', '}', '(', ')', '!', '@', '#', '$', '%', '^', '&', '*', '+', '=', '|', ';', ':', '<', '>', '?', '~', '`', '\'', '"':
			return true
		}
	}
	return false
}
