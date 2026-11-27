// Edited by nc.ai 0.8.7.7 on macbook 2026-10-16 22:50:49
package redact

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

var (
	bearerRe = regexp.MustCompile(`(?i)(bearer\s+)[a-z0-9._\-+=/]{8,}`)
	skRe     = regexp.MustCompile(`(?i)\b(sk-[a-z0-9_\-]{8,})`)
	zaiRe    = regexp.MustCompile(`(?i)\b(zai-[a-z0-9_\-]{8,})`)
	// urlCredRe masks credentials embedded in URLs: scheme://user:pass@host.
	urlCredRe = regexp.MustCompile(`(?i)([a-z][a-z0-9+.\-]*://)([^\s/@]+)@`)
	// basicRe masks Authorization: Basic <base64>.
	basicRe = regexp.MustCompile(`(?i)(authorization:\s*basic\s+)[a-z0-9+/=]{6,}`)
	keyEqRe = regexp.MustCompile(`(?i)((?:api[_-]?key|access[_-]?token|secret|password|passwd|authorization)["']?\s*[:=]\s*["']?)([^\s"'\\]{6,})`)
	pemRe   = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`)
)

// String masks credentials that must not leak into LLM context, logs, or UI.
func String(s string) string {
	if s == "" {
		return s
	}
	out := pemRe.ReplaceAllString(s, "-----BEGIN PRIVATE KEY-----\n***\n-----END PRIVATE KEY-----")
	out = bearerRe.ReplaceAllString(out, "${1}***")
	out = skRe.ReplaceAllString(out, "sk-***")
	out = zaiRe.ReplaceAllString(out, "zai-***")
	out = urlCredRe.ReplaceAllString(out, "${1}***@")
	out = basicRe.ReplaceAllString(out, "${1}***")
	out = keyEqRe.ReplaceAllString(out, "${1}***")
	return out
}

// LooksSecret reports whether s likely contains a credential worth masking.
func LooksSecret(s string) bool {
	l := strings.ToLower(s)
	if strings.Contains(l, "bearer ") || strings.Contains(l, "sk-") || strings.Contains(l, "zai-") {
		return true
	}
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
	return strings.Contains(l, "api_key") || strings.Contains(l, "api-key") ||
		strings.Contains(l, "begin ") && strings.Contains(l, "private key")
}

var (
	// envAssignRe matches NAME=value / NAME: value, including $env:NAME and $NAME.
	envAssignRe = regexp.MustCompile(`(?i)((?:\$env:|\$)?[\pL_][\pL0-9_]*)(\s*[:=]\s*)("[^"\n]*"|'[^'\n]*'|[^\s;&|(){}]{1,})`)
	// jsonKeyRe matches "key": value pairs in JSON tool arguments, where the key
	// is wrapped in quotes (e.g. {"user": "papatramp"}).
	jsonKeyRe = regexp.MustCompile(`(?i)("[^"\n]*?(?:password|passwd|passphrase|pwd|secret|token|api[_-]?key|apikey|access[_-]?key|private[_-]?key|credential|bearer|session[_-]?id|cookie|login|username|user|парол\pL*|логин\pL*|пользовател\pL*)[^"\n]*?")(\s*:\s*)("(?:[^"\\\n]|\\.)*"|[^\s,;}]+)`)
	// secretNameRe matches assignment keys that usually hold credentials.
	secretNameRe = regexp.MustCompile(`(?i)(password|passwd|passphrase|pwd|secret|token|api[_-]?key|apikey|access[_-]?key|private[_-]?key|credential|bearer|session[_-]?id|cookie|login|username|user|парол\pL*|логин\pL*|пользовател\pL*)`)
	// flagAssignRe matches CLI flags like --password x, -p=x, /password:x.
	flagAssignRe = regexp.MustCompile(`(?i)((?:--?|/)(?:password|passwd|passphrase|pwd|secret|token|api[_-]?key|apikey|access[_-]?key|private[_-]?key|credential|login|username|user))(\s+|[:=]\s*)("[^"\n]*"|'[^'\n]*'|[^\s;&|(){}]{2,})`)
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
	userValueRe = regexp.MustCompile(`(?i)^(?:логин\pL*|парол\pL*|токен\pL*|ключ\pL*|доступ\pL*|креды|username|password\pL*|passwd|passphrase|pwd|token|secret|apikey|api[_-]?key|credential\pL*)$`)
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

// Secrets вытаскивает из сообщения пользователя значения, которые стоит скрыть:
// сначала по явным шаблонам (JSON-ключи, NAME=value, --флаги, sk-/token/URL),
// затем по свободной форме «логин X, пароль Y» — до трёх слов после ключевого.
func Secrets(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	add := func(v string) {
		appendOut := func(p string) {
			p = strings.Trim(strings.TrimSpace(p), trimValue)
			if len([]rune(p)) < minSecretLen || cyrillicRe.MatchString(p) {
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
		if len(m) > 3 && isSecretAssignment(m[1], strings.Trim(m[3], `"'`)) {
			add(strings.Trim(m[3], `"'`))
		}
	}
	for _, m := range skRe.FindAllStringSubmatch(s, -1) {
		add(m[1])
	}
	for _, m := range zaiRe.FindAllStringSubmatch(s, -1) {
		add(m[1])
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
			if valueStopRe.MatchString(cand) {
				// «logins», «user» и прочие слова-ключи — не значения.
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

// stopPipeWords — слова, которые не запоминаем из pipe-строк: это обычные
// колонки статусов, а не креды. Снижает ложные маски в выводе команд.
var stopPipeWords = map[string]bool{
	"status": true, "running": true, "exited": true, "created": true, "restarting": true,
	"name": true, "names": true, "id": true, "ids": true, "type": true,
	"value": true, "true": true, "false": true, "null": true, "none": true,
	"active": true, "ready": true, "done": true, "ok": true, "yes": true,
	"no": true, "on": true, "off": true, "up": true, "down": true,
}

// looksLikeFile reports whether s ends with a file extension — такой «пароль»
// (docs/TZ.md) секретом не является.
func looksLikeFile(s string) bool {
	s = strings.TrimRight(strings.TrimSpace(s), trimValue)
	return fileExtRe.MatchString(s)
}

// rememberableLogin решает, стоит ли прятать логин. Типовые (Admin/user) и
// короткие обычные слова (deploy) не трогаем; личные логины — длинные или с
// цифрой/символом — прячем.
func rememberableLogin(s string) bool {
	if stopCredValue[strings.ToLower(s)] || cyrillicRe.MatchString(s) {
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
		if !stopCredValue[pp] && len([]rune(pass)) >= minSecretLen && !cyrillicRe.MatchString(pass) {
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
func rememberCredLine(line string) {
	for _, v := range credLineParts(line) {
		rememberOne(v)
	}
}

// rememberOne запоминает одно значение, если оно достаточно длинное и не
// кириллица (кириллицу не трогаем — это слова инструкции, а не секрет).
func rememberOne(v string) {
	v = strings.Trim(strings.TrimSpace(v), trimValue)
	if len([]rune(v)) < minSecretLen || cyrillicRe.MatchString(v) {
		return
	}
	Remember(v)
}

func rememberParts(v string) {
	v = strings.Trim(strings.TrimSpace(v), trimValue)
	rememberOne(v)
	for _, p := range splitCredParts(v) {
		rememberOne(p)
	}
}

// rememberPipeLine запоминает поля pipe-строки (формат «host|user|pass|…» из
// local/logins): первое поле — хост/префикс — пропускаем, остальные могут быть
// логином и паролем.
func rememberPipeLine(line string) {
	if !strings.Contains(line, "|") {
		return
	}
	fields := strings.Split(line, "|")
	if len(fields) < 3 {
		return
	}
	for i := 1; i < len(fields); i++ {
		f := strings.Trim(strings.TrimSpace(fields[i]), trimValue)
		if stopPipeWords[strings.ToLower(f)] {
			continue
		}
		rememberOne(f)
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
	for _, re := range []*regexp.Regexp{jsonKeyRe, flagAssignRe} {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if len(m) > 3 {
				rememberParts(m[3])
			}
		}
	}
	for _, m := range envAssignRe.FindAllStringSubmatch(s, -1) {
		if len(m) > 3 && isSecretAssignment(m[1], strings.Trim(m[3], `"'`)) {
			rememberParts(m[3])
		}
	}
	for _, m := range urlCredRe.FindAllStringSubmatch(s, -1) {
		rememberParts(m[2])
	}
	for _, m := range skRe.FindAllStringSubmatch(s, -1) {
		rememberParts(m[1])
	}
	for _, m := range zaiRe.FindAllStringSubmatch(s, -1) {
		rememberParts(m[1])
	}
	for _, line := range strings.Split(s, "\n") {
		rememberPipeLine(line)
		rememberCredLine(line)
	}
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
		if isSecretAssignment(name, strings.Trim(val, "\"'")) {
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

// isSecretAssignment reports whether NAME=value looks like a credential: the
// name is a secret keyword, an env-style assignment (ALL_CAPS + secret-ish
// value), or a $VAR/$env:VAR. Used both for showing (Display) and for
// remembering values from the user's message (Secrets).
func isSecretAssignment(name, raw string) bool {
	switch {
	case strings.HasPrefix(name, "$"): // $env:NAME= / $NAME= is always a command assignment
		return true
	case secretNameRe.MatchString(name):
		return true
	case envStyleName(name) && looksSecretishValue(raw): // ZP='[...]' style
		return true
	}
	return false
}

// envStyleName reports whether name looks like an environment variable
// (ALL_CAPS_WITH_UNDERSCORES), e.g. ZP, PYTHONIOENCODING, DATABASE_URL.
func envStyleName(name string) bool {
	name = strings.TrimPrefix(name, "$env:")
	name = strings.TrimPrefix(name, "$")
	if name == "" {
		return false
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			hasLetter = true
		case r >= '0' && r <= '9', r == '_':
			// digits and underscores are fine inside an env-style name
		default:
			return false
		}
	}
	return hasLetter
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
