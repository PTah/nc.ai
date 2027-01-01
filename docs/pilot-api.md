<!-- Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:58:36 -->
# Pilot API — контракт стека управления экраном

Дата: 2026-12-25. Статус: **P0–P6 в 2.0.0**, переключение окон и мониторов в **2.0.1**, жесты копирования в **2.0.2** (controller + редкий vlm; stream/голос с запасным still), исправления живучести в **2.0.3** (callback-слоты, confirm/ask, дубли действий, focus_lost), тёмные кадры, кэш процессов, centroid-маркер и owned-попапы в **2.0.4**. Обзор «зачем и какие режимы» —
[`docs/reports/2026-12-25-computer-use.md`](reports/2026-12-25-computer-use.md).

Pilot — отдельный runtime внутри `NotCursor.exe`. Кодинг-агент (`internal/agent`) к нему
не подмешивается: Agent может только запустить сессию с целью и остановить её.

**Цель стека (подтверждена):** агент через ИИ умеет всё, что человек делает за этим
компьютером — в любой программе, игре, на рабочем столе и в прочих областях, куда
человек доходит глазами, мышью и клавиатурой. Не интеграция «под продукт», а
универсальный оператор. Режимы `ui` и `realtime` отличаются темпом, не списком
разрешённых программ. Новая программа не требует нового плагина: достаточно увидеть
экран и суметь нажать то же, что нажал бы человек.

Имена пакетов совпадают с кодом. P0–P6 уже в дереве.

Как включить Pilot, выбрать окно, задать цель и остановить сессию —
[`docs/pilot.md`](pilot.md).

---

## 1. Инварианты

Их нельзя нарушать ни на одном этапе P0–P6.

1. **Одна сессия Pilot на процесс.** Второй `Start` при живой сессии — ошибка `pilot_busy`.
2. **Ввод принадлежит Input-потоку.** Клики, движение мыши и клавиши исполняет только Input.
   Policy и Agent сами Win32/`SendInput` не вызывают: они пишут Intent, Input нажимает.
3. **Любой выход из `running`/`paused` заканчивается `release_all`.** Отпускаются все клавиши
   и кнопки мыши, которые Pilot держал: иначе после стопа залипнет Ctrl, Shift, drag или ЛКМ.
4. **Input не ждёт модель.** Пока Policy думает, тик ввода продолжает hold / простой.
5. **Кадры не едут через Wails целиком.** UI получает метаданные и редкое превью; Policy
   читает кадр в процессе.
6. **Кадры не пишутся в `agent.log`, chatstore и историю Agent.** В лог — seq, размер, ошибка.
7. **Скрытого режима нет.** Нет HUD / нет явного Start — нет захвата и нет синтетического ввода.
8. **Субагенты Agent не получают Input и не стартуют Pilot.**
9. **Координаты Policy — в пространстве кадра модели.** Пересчёт в пиксели монитора делает Capture.
10. **`mouse_abs` и `mouse_rel` не исполняются в одном тике.** В `ui` основной ход — abs;
    в `realtime` — rel, плюс abs-клик по меню/HUD после паузы. Не смешивать в одном тике.
11. **Стоп важнее очереди.** Safety сбрасывает очередь и отпускает ввод, не дожидаясь Policy.
12. **Физический ввод пользователя главнее синтетического.** Takeover = pause + `release_all`.
13. **Полнота рук.** Input умеет всё, что умеет человек с HID: навести, кликнуть любой
    кнопкой, удержать, протянуть, прокрутить, нажать/держать клавишу, аккорд, набрать текст,
    переключить окно. Нет белого списка «только Export» или «только WASD».
14. **Полнота глаз.** Capture видит то же, что монитор: рабочий стол, несколько окон,
    fullscreen-игру. Не DOM конкретной программы.

---

## 2. Раскладка пакетов

```text
internal/pilot/                 Session, state machine, фасад для app.go
internal/pilot/capture/         окна, мониторы, кольцевой буфер кадров
internal/pilot/observe/         даунскейл, сборка Observation
internal/pilot/policy/          интерфейс Policy + реализации vlm / script / controller
internal/pilot/input/           очередь Op, тик, held-state, release_all
internal/pilot/safety/          разрешения, kill switch, takeover, confirm
internal/pilot/overlay/         HUD поверх цели (native always-on-top)
```

Платформенный код — как уже принято в репо: `*_windows.go` / `*_darwin.go` / `*_other.go`.
На неподдержанной ОС фасад возвращает `pilot_unsupported`.

`app.go` держит `*pilot.Runtime` рядом с `mcp.Manager`. События — канал `pilot:event`,
не `agent:event`.

---

## 3. Состояния сессии

```text
                 Start()
    idle ──────────────────► arming
                               │ разрешения, цель, первый кадр, HUD, фокус
                               ▼
                            running ◄──────── resume / новая цель
                               │
                    pause / takeover / confirm
                               ▼
                            paused
                               │
              Stop / Esc×2 / shutdown / fatal
                               ▼
                           stopping ── release_all, спрятать HUD ──► idle
```

| Состояние | Capture | Policy | Input | HUD |
|---|---|---|---|---|
| `idle` | выкл | выкл | `release_all` уже сделан | скрыт |
| `arming` | пробный кадр | выкл | выкл | «запуск…» |
| `running` | кольцо пишется | решает | исполняет очередь | цель, режим, held |
| `paused` | можно держать последний кадр | выкл | `release_all`, очередь пуста | причина паузы, Resume/Stop |
| `stopping` | стоп | cancel ctx | `release_all` | «стоп» |

Переходы только через `Runtime`. UI и Agent не двигают поля сессии сами.

Причины паузы (`PauseReason`):

| Код | Когда |
|---|---|
| `user` | кнопка Pause |
| `takeover` | физическая мышь/клавиатура пользователя |
| `focus_lost` | целевое окно не на переднем плане; само NotCursor считается своим — панель и превью можно нажимать |
| `confirm` | режим `ui` ждёт разрешения на опасное действие |
| `black_frame` | захват дал пустой/защищённый кадр |
| `target_lost` | окно закрыли или монитор пропал |

`Resume` из `paused` разрешён, если цель жива и нет незакрытого `confirm`. Иначе сначала
ответ пользователя или новый выбор цели.

---

## 4. Цель захвата

```go
type TargetKind string

const (
    TargetWindow  TargetKind = "window"
    TargetMonitor TargetKind = "monitor"
    TargetDesktop TargetKind = "desktop" // все мониторы; только режим ui
)

type Target struct {
    Kind      TargetKind `json:"kind"`
    WindowID  string     `json:"windowId,omitempty"`  // стабильный id на время жизни окна
    MonitorID string     `json:"monitorId,omitempty"`
    Title     string     `json:"title,omitempty"`
    PID       int        `json:"pid,omitempty"`
    Exe       string     `json:"exe,omitempty"`       // basename, без полного пути пользователя
}

type Rect struct {
    X, Y, W, H int `json:"x" json:"y" json:"w" json:"h"` // пиксели virtual screen
}

type WindowInfo struct {
    Target
    Rect      Rect `json:"rect"`
    Minimized bool `json:"minimized"`
    Foreground bool `json:"foreground"`
}

type MonitorInfo struct {
    ID      string `json:"id"`
    Rect    Rect   `json:"rect"`
    DPI     int    `json:"dpi"`
    Primary bool   `json:"primary"`
}
```

Правила выбора:

- Игра в exclusive fullscreen: `window` часто даёт чёрный кадр → сессия сама
  предлагает/переключает `monitor`, на котором висит процесс. В статусе это видно.
- `desktop` в `realtime` запрещён: слишком широко и дорого.
- `WindowID` не переживает перезапуск процесса игры. После `target_lost` нужен новый `Start`
  или `Retarget`.

---

## 5. Кадр

Три пространства координат:

| Имя | Что это | Кто говорит |
|---|---|---|
| `model` | кадр после даунскейла, ширина `ModelFrameWidth` (по умолчанию 1280), высота пропорциональна | Policy, клики `ui` |
| `native` | пиксели захваченной поверхности (окно или монитор) | Capture внутри |
| `screen` | virtual screen ОС, с учётом отрицательных координат второго монитора | Input / ОС |

Policy **никогда** не получает `screen`. Иначе ломаются DPI и мультимонитор.

Экран — это видео: поток сырых кадров. JPEG/PNG только на границе наружу
(vision API, превью). Внутри кольцо хранит пиксели. Подробности — ниже после `Frame`.

```go
type Frame struct {
    Seq        uint64    // монотонно внутри сессии, с 1
    CapturedAt time.Time
    Target     Target

    NativeW, NativeH int
    DPI              int
    ModelW, ModelH   int

    Pix    []byte // BGRA после даунскейла; кольцо хранит пиксели, не JPEG
    Black  bool   // кадр пустой, protected content или сбой API
    Cursor struct{ ModelX, ModelY int }

    HeldKeys []string // снимок на момент кадра, канон имён — §7
    HeldBtns []string // left|right|middle
}

type Still struct { // только граница: модель или превью
    MIME  string // image/png | image/jpeg
    Bytes []byte
}

type FrameMeta struct { // то, что можно отдать в UI / лог
    Seq, NativeW, NativeH, ModelW, ModelH, DPI int
    Black                                      bool
    CapturedAtUnixMs                           int64
}
```

Кольцо (`capture.Ring`):

- Ёмкость: `ui` — 4 кадра, `realtime` — 16. В слоте сырые пиксели, не файл.
- Писатель один (поток Capture). Читатели берут копию метаданных + указатель на
  пиксели последнего завершённого кадра (`Latest`) или пачку `LatestN(n)`.
- Старый кадр перезаписывается. Policy, опоздавшая на 2 секунды, видит **новый** кадр,
  не очередь устаревших.
- `BlackStreak` ≥ 3 подряд → пауза `black_frame`.
- Кодирование в `Still` делает Observe в момент запроса Policy/UI, не Capture на каждый кадр.

Частота захвата (настройка, потолок):

| Режим | Capture (сырые кадры) | Превью в UI | В Policy |
|---|---|---|---|
| `ui` | 5 кадр/с | 2 кадр/с, ≤ 480 px | still PNG, обычно 1 кадр |
| `realtime` | 20 кадр/с | 2 кадр/с | пачка still 2–4 или video на P6; не чаще 5 решений/с на текущих API |

Даунскейл: сохранить aspect, ширина = `min(nativeW, ModelFrameWidth)`, фильтр —
быстрый bilinear, выход — BGRA. Кодирование границы: `ui` → PNG (текст и тонкие
линии редактора JPEG портит); `realtime` still → JPEG q≈80 только если провайдер
не тянет PNG такого размера; превью UI → JPEG q≈55 (это глаз человека, не модели).
JPEG в кольце запрещён: lossy, повторное пережимание, controller должен видеть
те же пиксели, что и клик.

`ModelToScreen(x, y)`:

```text
nx = round(x * NativeW / ModelW)
ny = round(y * NativeH / ModelH)
screen = origin(target) + (nx, ny)     // origin учитывает DPI и рамку окна
```

Клиентская область окна, не внешняя рамка: клик в `(0,0)` — левый верх содержимого.
Курсор в `Frame` тоже в `model`.

---

## 6. Наблюдение для Policy

```go
type Mode string

const (
    ModeUI       Mode = "ui"
    ModeRealtime Mode = "realtime"
)

type Observation struct {
    SessionID string
    Mode      Mode
    Goal      string
    Target    Target
    Frame     Frame          // текущий
    Recent    []FrameMeta    // без пикселей
    RecentPix [][]byte       // 0..3 предыдущих BGRA model-size; пусто в первом тике ui

    HeldKeys []string
    HeldBtns []string
    FocusOK  bool

    LastIntent string
    LastError  string
    Step       int           // номер решения Policy в сессии

    Windows  []WindowInfo    // видимые окна и монитор каждого
    Monitors []MonitorInfo
}
```

В `ui` достаточно `Frame` + `Goal`. В `realtime` Observe кладёт `RecentPix`, чтобы
политика видела движение по тем же пикселям, что и клик. На границе `vlm` пачка
кодируется в still (PNG/JPEG). Сырой поток 20 fps и настоящий video API — этап P6,
другой транспорт Policy, не смена формата кольца.

Текст для VLM (собирает `policy/vlm`, не UI):

```text
mode=ui|realtime
goal: …
target: title / kind window=… monitor=…
frame: seq=… model=1280x720 native=1920x1080 dpi=96
held: ctrl, shift, mouse_left
cursor: 640,400
step: N
monitors:
- id=… primary=true rect=0,0 1920x1080
windows:
- id=… monitor=… exe=… title="…" fg=false
Предыдущие кадры приложены как изображения, слева направо по времени.
Если цель не пустая, Runtime сначала просит план шагов и кладёт текущий шаг в сообщение модели.
Ответь одним JSON Decision, без markdown.
```

На границе `vlm` still кладутся в `llm.UserMultimodal` (`image_url`). Текущие
провайдеры принимают PNG и JPEG; внутренний `Frame` от этого не становится JPEG.
Историю решений в облако целиком не тащим: в запросе цель + последние кадры + held +
короткий last intent. Иначе контекст растёт линейно со временем игры.

---

## 7. Действия

Два уровня. Policy пишет **Intent**. Controller раскрывает его в **Op**. Input исполняет Op.

### 7.1. Имена клавиш

Канон — USB HID / DOM `KeyboardEvent.code` в нижнем регистре без префикса:

`key_w`, `key_a`, `key_s`, `key_d`, `space`, `shift`, `ctrl`, `alt`, `esc`, `tab`,
`enter`, `digit_1`… `arrow_up`, `f1`… `mouse` отдельно.

Неизвестное имя — ошибка шага, ввод не делается. Раскладка ОС на `key_*` не влияет
(это физическая клавиша). Печать текста — только `type`, она уже зависит от раскладки.

### 7.2. Intent (то, что возвращает Policy)

```go
type Intent struct {
    ID   string `json:"id"`   // uuid, выдаёт Policy или Runtime
    Kind string `json:"kind"`
    // click | dblclick | rclick | hover | drag | scroll | move | type | hotkey
    // hold | release | btn_hold | look | wait | switch | say | done | ask | noop
    // Полный HID человека: см. §7.4. Нет урезанного набора «только для редактора».

    X, Y   int    `json:"x,omitempty"`   // model space
    X2, Y2 int    `json:"x2,omitempty"`  // drag end
    DX, DY int    `json:"dx,omitempty"`  // look, realtime
    Button string `json:"button,omitempty"` // left|right|middle; default left

    Key    string   `json:"key,omitempty"`
    Keys   []string `json:"keys,omitempty"`   // hotkey: ["ctrl","key_s"]
    Text   string   `json:"text,omitempty"`
    HoldMs int      `json:"holdMs,omitempty"` // hold / wait; 0 = до следующего решения
    Wheel  int      `json:"wheel,omitempty"`  // + вверх, − вниз, шаг 120 как в ОС
    WindowID  string `json:"windowId,omitempty"`
    MonitorID string `json:"monitorId,omitempty"`
    Title     string `json:"title,omitempty"`
    Exe       string `json:"exe,omitempty"`
    Surface   string `json:"surface,omitempty"` // window | monitor | desktop

    ConfirmKind string `json:"confirmKind,omitempty"` // send|delete|pay|system|password|other
    Message     string `json:"message,omitempty"`     // say / ask / HUD
}

type Decision struct {
    Intent     string   `json:"intent"`     // одна строка на HUD
    Actions    []Intent `json:"actions"`    // очередь на этот шаг; пусто = noop
    Done       bool     `json:"done"`       // цель достигнута → stopping
    StepDone   bool     `json:"stepDone,omitempty"` // текущий шаг плана выполнен
    Replan     bool     `json:"replan,omitempty"`   // шаг не сходится с экраном
    AskUser    string   `json:"askUser,omitempty"`
    Confidence float64  `json:"confidence,omitempty"`
}
```

Ограничения шага:

- `ui`: не больше 8 Intent за решение; между кликами Input сам вставляет паузу 40–80 мс.
- `realtime`: не больше 4 Intent; типично `hold`/`look`/`release`. Клики по HUD игры допустимы.
- `done` и `ask` завершают обработку остальных action в этом решении.
- `say` только обновляет HUD/чат, ввод не трогает.

### 7.3. Op (очередь Input)

```go
type OpKind string

const (
    OpKeyDown    OpKind = "key_down"
    OpKeyUp      OpKind = "key_up"
    OpMouseAbs   OpKind = "mouse_abs"   // screen после пересчёта; только ui
    OpMouseRel   OpKind = "mouse_rel"   // dx,dy; только realtime
    OpMouseBtn   OpKind = "mouse_btn"   // down|up + button
    OpWheel      OpKind = "wheel"
    OpType       OpKind = "type"
    OpWait       OpKind = "wait"
    OpReleaseAll OpKind = "release_all"
    OpFocus      OpKind = "focus_target"
)

type Op struct {
    Kind   OpKind
    Key    string
    Button string
    Down   bool
    X, Y   int // screen для mouse_abs
    DX, DY int
    Text   string
    Wheel  int
    WaitMs int
    Source string // policy|controller|safety|user
}
```

Раскрытие (Controller):

| Intent | Op |
|---|---|
| `click` | `mouse_abs` → `mouse_btn down` → wait 30 ms → `mouse_btn up` |
| `dblclick` | два `click` с паузой 50 ms |
| `rclick` | как `click`, кнопка `right` |
| `hover` / `move` | только `mouse_abs` (подсказка, прицел меню) |
| `drag` | abs start → btn down → abs end (несколько шагов) → btn up |
| `scroll` | `mouse_abs` при необходимости → `wheel` |
| `hold` | `key_down`; если `HoldMs>0` — таймер → `key_up` |
| `btn_hold` | `mouse_btn down`; держать до `release` / `HoldMs` |
| `release` | `key_up` или btn up |
| `look` | `mouse_rel` (можно дробить на тики, чтобы не телепортировать камеру) |
| `hotkey` | downs в порядке Keys, ups в обратном |
| `type` | `OpType`; перед этим фокус на цели |
| `wait` | `OpWait` |
| `switch` | смена цели: окно, монитор или стол; `release_all`, фокус, новый кадр |
| любой стоп | один `OpReleaseAll` в голову очереди, остальное выбросить |

`hold` с `HoldMs=0` держит клавишу, пока не придёт `release`, новый `hold` той же клавиши,
пауза или стоп. Так удержание (клавиша, кнопка мыши, модификатор) живёт, пока Policy думает.

Очередь: ёмкость 64 Op. Переполнение — ошибка шага, не молчаливый drop (кроме Safety:
она всегда может вставить `release_all`).

Тик Input: `ui` 16 ms, `realtime` 8 ms. На тике: проверить Safety → снять Op → исполнить
→ обновить held-state. `OpWait` не блокирует Safety: стоп срабатывает внутри ожидания.

### 7.4. Что значит «как человек»

Человек за компьютером делает конечный набор вещей. Pilot обязан уметь каждую, иначе
это не полное управление экраном.

| Человек | Pilot |
|---|---|
| Смотрит на стол, окно, игру, второй монитор | Capture: `desktop` / `window` / `monitor` |
| Читает надписи, видит кнопки, врага, таймлайн | Policy по кадру (пиксели), не API программы |
| Ведёт мышь, наводит, кликает ЛКМ/ПКМ/СКМ | `move` `hover` `click` `rclick` + `button` |
| Тянет клип, рамку, слайдер | `drag` |
| Крутит колесо | `scroll` |
| Печатает текст | `type` |
| Жмёт Ctrl+S, Alt+Tab, Esc | `hotkey` |
| Держит клавишу, Shift или кнопку мыши | `hold` / `btn_hold` |
| Крутит камеру в игре | `look` (`mouse_rel`) |
| Ждёт загрузку, анимацию | `wait` + следующий кадр |
| Переключается между окнами и мониторами | `switch` по `windowId` / `title` / `monitorId` / `surface` |
| Копирует через буфер | `click` / `dblclick` / `rclick`+меню или Ctrl+C, `switch`, Ctrl+V |
| Останавливается, когда сам взял мышь | Safety takeover |

Чего человек **не** делает и Pilot тоже не делает: не лезет в память игры, не вызывает
скрытый API редактора, не обходит защиту. Если человек может сделать это за этим компьютером глазами и руками —
это должен уметь Pilot, без плагина под программу. Если действие невозможно человеку
за этим экраном (UAC, чужой ПК, античит режет синтетический ввод) — стек честно
останавливается. Качество «понял любую программу» наращивает Policy; отказ делать
действие из‑за отсутствия интеграции — ошибка архитектуры.

Полнота **рук** достижима инженерией Input/Capture. Полнота **головы** (понять любую
программу и успеть в шутере) упирается в модель и темп зрения, не в список Intent.
Поэтому контракт требует полный HID сразу, а качество решений наращивает Policy.

Ограничение режимов: в `realtime` абсолютный клик по HUD игры разрешён (`click` после
паузы `look`); нельзя в одном тике мешать `mouse_abs` и `mouse_rel`. В `ui` относительный
обзор не нужен, но hover/rclick/drag обязательны — иначе рабочий стол и редактор
не пройти «как человек».

---

## 8. Policy

```go
type Policy interface {
    Name() string
    Decide(ctx context.Context, obs Observation) (Decision, error)
}
```

Реализации по этапам:

| Name | Этап | Поведение |
|---|---|---|
| `script` | P0–P2 | заранее заданный список Decision; для тестов и ручного прогона |
| `vlm` | P3 | chat-запрос со still (PNG/JPEG с границы Observe), разбор JSON Decision |
| `controller` | P5 | нижний этаж: держит last hold, трекинг по сырым пикселям кольца; верх зовёт `vlm` редко |
| `stream` | P6 | realtime video API: кадры кодируются как видео, не как слайды JPEG |

`vlm` использует тот же `llm.Provider`, что выбран для чата, но **отдельный** запрос,
не tool-loop Agent. Модель — vision того же провайдера (`Runner.visionModel` уже умеет
выбирать). Local без vision: Start в режиме с Policy `vlm` запрещён, ошибка
`pilot_need_vision`.

Таймаут `Decide`: `ui` 30 с, `realtime` 4 с. По таймауту в `realtime` — не стоп сессии,
а `noop` + строка на HUD «модель не успела»; hold сохраняется. Три таймаута подряд —
пауза `user` с текстом.

Отмена: `Stop`/`Pause` cancel'ят ctx текущего `Decide`. Опоздавший ответ отбрасывается
по `session gen`.

Парсер Decision: только JSON-объект. Мусор → один retry с текстом ошибки; второй мусор →
пауза. Координаты вне `[0, ModelW) × [0, ModelH)` клипуются, в лог пишется clip.

---

## 9. Safety

```go
type Permissions struct {
    CaptureOK bool   `json:"captureOk"` // Windows: обычно true; macOS: Screen Recording
    InputOK   bool   `json:"inputOk"`   // macOS: Accessibility; Windows: true, но UAC/игры бывают
    Detail    string `json:"detail,omitempty"`
}

type Guard interface {
    Permissions() Permissions
    AllowStart(t Target, mode Mode) error
    BeforeIntent(mode Mode, in Intent) (allow bool, confirmKind string)
    ReleaseAll() // дубль на случай, если Input-поток умер
}
```

Старт:

- Пользователь явно вызвал Start (кнопка, хоткей, подтверждённый `pilot_start`).
- HUD создан и виден.
- Цель существует, не minimized (иначе сначала restore + focus).
- Показано предупреждение про онлайн-игры / ToS, если `exe` похож на известный лаунчер
  или пользователь включил `realtime`. Один раз на сессию, не на каждый шаг.

Kill switch (глобальный, потому что фокус в игре, окно NotCursor не активно):

| Сигнал | Действие |
|---|---|
| Esc, нажатый дважды за 400 ms | `Stop("esc")` |
| Хоткей Stop (по умолчанию `Ctrl+Shift+F12`) | `Stop("hotkey")` |
| Кнопка HUD | `Stop("hud")` |
| Физическая мышь сдвинулась ≥ `TakeoverMousePx` (default 12) **без** флага injected | `Pause("takeover")` |
| Физическая клавиша, которой нет в текущем held Pilot | `Pause("takeover")` |
| Закрытие NotCursor / `shutdown` | `Stop("shutdown")` затем `release_all` |

Отличие своего ввода от чужого: на Windows — low-level hook и `LLMHF_INJECTED` /
`LLKHF_INJECTED`. На macOS — `CGEventSource` / pid источника. Без этого takeover
не включать: иначе Pilot будет сам себя ставить на паузу.

Опасные Intent в `ui` (`BeforeIntent` → confirm): отправка сообщения, удаление,
оплата, системные настройки, UAC, поле пароля (если Observe/UI tree это увидел),
`confirmKind` от модели. Пока висит confirm — состояние `paused`, ввод отпущен.

В `realtime` диалог на каждый шаг запрещён. Вместо этого: цель зафиксирована,
уход фокуса = пауза, Stop всегда доступен.

UAC / secure desktop: синтетический ввод туда не доходит. Сессия → `paused` +
текст «подтвердите запрос Windows сами».

---

## 10. Фасад Runtime

```go
type StartRequest struct {
    Mode       Mode   `json:"mode"`                 // ui | realtime
    Goal       string `json:"goal"`
    Target     Target `json:"target"`
    Policy     string `json:"policy,omitempty"`     // пусто = vlm; для тестов script
    ChatSessionID string `json:"chatSessionId,omitempty"` // куда писать статус
}

type Status struct {
    State       string   `json:"state"`
    SessionID   string   `json:"sessionId,omitempty"`
    Mode        Mode     `json:"mode,omitempty"`
    Goal        string   `json:"goal,omitempty"`
    Target      Target   `json:"target,omitempty"`
    PauseReason string   `json:"pauseReason,omitempty"`
    Intent      string   `json:"intent,omitempty"`
    HeldKeys    []string `json:"heldKeys,omitempty"`
    Frame       FrameMeta `json:"frame,omitempty"`
    Policy      string   `json:"policy,omitempty"`
    LastError   string   `json:"lastError,omitempty"`
    Step        int      `json:"step"`
    PlanStep    int      `json:"planStep,omitempty"`
    PlanTotal   int      `json:"planTotal,omitempty"`
    PlanText    string   `json:"planText,omitempty"`
}

type Runtime struct { /* capture, ring, input, safety, overlay, policy, mu, gen */ }

func (r *Runtime) ListWindows() []WindowInfo
func (r *Runtime) ListMonitors() []MonitorInfo
func (r *Runtime) Permissions() Permissions
func (r *Runtime) RequestPermissions() error // открыть системный диалог ОС

func (r *Runtime) Start(ctx context.Context, req StartRequest) (Status, error)
func (r *Runtime) Stop(reason string) Status
func (r *Runtime) Pause(reason string) Status
func (r *Runtime) Resume() (Status, error)
func (r *Runtime) SetGoal(goal string) (Status, error)
func (r *Runtime) Retarget(t Target) (Status, error)
func (r *Runtime) Status() Status
func (r *Runtime) AnswerConfirm(allow bool) error
```

`Start` синхронно доводит до `running` или возвращает ошибку и остаётся/`idle`.
Долгий цикл крутится в горутинах Runtime, не в вызывающем Wails-методе.

`Retarget` и Intent `switch` меняют окно, монитор или стол без новой сессии: отпускают ввод, фокусируют окно и сразу берут кадр новой цели.
`SetGoal` не перезапускает захват: новая цель попадает в следующее Observation.
В `realtime` это основной способ рулить голосом/чатом («теперь налево»).

Поколение `gen` растёт на каждом Start/Stop. Все горутины сверяют gen, как
`runGens` у Agent.

---

## 11. Wails: методы и события

Методы на `App` (после `wails generate` появятся во фронте):

```go
func (a *App) PilotListWindows() []pilot.WindowInfo
func (a *App) PilotListMonitors() []pilot.MonitorInfo
func (a *App) PilotPermissions() pilot.Permissions
func (a *App) PilotRequestPermissions() error
func (a *App) PilotStart(req pilot.StartRequest) (pilot.Status, error)
func (a *App) PilotStop() pilot.Status
func (a *App) PilotPause() pilot.Status
func (a *App) PilotResume() (pilot.Status, error)
func (a *App) PilotSetGoal(goal string) (pilot.Status, error)
func (a *App) PilotRetarget(t pilot.Target) (pilot.Status, error)
func (a *App) PilotStatus() pilot.Status
func (a *App) PilotAnswerConfirm(allow bool) error
func (a *App) PilotAct(in pilot.Intent) error
func (a *App) PilotSetScript(steps []pilot.Decision)
func (a *App) PilotStreamOK() bool
```

Событие `pilot:event`:

```go
type UIEvent struct {
    Type      string     `json:"type"`
    // status | preview | intent | confirm | ask | error | stopped
    SessionID string     `json:"sessionId,omitempty"`
    Status    *Status    `json:"status,omitempty"`
    Preview   string     `json:"preview,omitempty"` // data:image/jpeg;base64 — только глаз пользователя
    Text      string     `json:"text,omitempty"`
    Confirm   string     `json:"confirm,omitempty"`
    Reason    string     `json:"reason,omitempty"`
}
```

`preview` не чаще 2 Гц и не пишется в chatstore. Полный кадр Policy во фронт не отдаём.

Чат Agent: при Start/Stop/Done/Error — одна служебная строка в указанный
`chatSessionId`, без картинок. Живой HUD важнее ленты чата.

---

## 12. Связь с Agent

Три инструмента, не больше. Кликов в Agent нет.

| Tool | Аргументы | Результат |
|---|---|---|
| `pilot_start` | `goal`, `mode`, опционально `window_title` / `pid` | JSON Status или ошибка |
| `pilot_stop` | нет | JSON Status |
| `pilot_status` | нет | JSON Status |

Поведение:

- `pilot_start` — опасный: подтверждение как у `run_terminal`, в Plan mode запрещён,
  в Lite/Explore/субагентах отсутствует.
- Если окно не указано — Agent не угадывает: возвращает список окон пользователю
  через `ask_user` или просит открыть панель Pilot.
- Пока Pilot `running`, Agent **не** вызывает `run_terminal` с `SendKeys` и не пытается
  дублировать ввод.
- Stop Agent (`StopAgent`) **не** останавливает Pilot: это разные контуры. Стоп Pilot —
  свой. Закрытие приложения останавливает оба.
- `pilot_start` не ждёт конца сессии: tool возвращается, когда состояние `running`.
  Итог пользователь видит на HUD; в чат можно дописать `pilot_status`.

Промпт Agent (добавка, когда Pilot включён в настройках):

```text
Для кликов по экрану, игр и чужих GUI не выдумывай координаты и не шли SendKeys.
Запусти pilot_start с целью и режимом ui или realtime. Сам экран не снимай.
```

---

## 13. Настройки

Отдельный объект в `settings.json`, секретов нет:

```json
{
  "pilot": {
    "enabled": false,
    "hotkeyStart": "Ctrl+Shift+F11",
    "hotkeyStop": "Ctrl+Shift+F12",
    "modelFrameWidth": 1280,
    "captureFpsUi": 5,
    "captureFpsRealtime": 20,
    "takeoverMousePx": 12,
    "preview": true,
    "warnOnlineGames": true
  }
}
```

`enabled: false` по умолчанию: панели и хоткеев нет, инструменты Agent не регистрируются.
Ключи провайдера Pilot не хранит — берёт текущий чат-провайдер.

---

## 14. Ошибки

Все ошибки фасада — стабильный код + человеческий текст. UI показывает текст, лог — код.

| Код | Когда |
|---|---|
| `pilot_disabled` | `enabled: false` |
| `pilot_unsupported` | ОС без capture/input |
| `pilot_busy` | сессия уже не `idle` |
| `pilot_need_vision` | Policy `vlm`, модель без картинок |
| `pilot_no_permission` | нет Screen Recording / Accessibility |
| `pilot_bad_target` | окно/монитор не найдены |
| `pilot_black_frame` | старт не получил живой кадр |
| `pilot_focus` | не удалось вывести цель на передний план |
| `pilot_bad_intent` | неизвестный kind/key или координаты |
| `pilot_policy` | модель/парсер |
| `pilot_stopped` | действие после Stop |

`Start` при ошибке не оставляет процесс с зажатыми клавишами: defer `release_all`.

---

## 15. Потоки

```text
main/Wails     Start/Stop/UI events
capture        цикл FPS → Ring
observe        по запросу Policy: Latest → даунскейл BGRA → Still только на границе vlm
policy         Decide; может блокироваться на сети
input          тик 8/16 ms; единственный, кто шлёт ввод
safety hook    ОС-поток хука; только флаги + сигнал Runtime
overlay        обновление HUD; не чаще 10 Гц
```

Запрещено: вызывать `Decide` из тика Input; слать EventsEmit полного кадра;
держать `Runtime.mu` на время сетевого запроса.

Watchdog: если Input-тик не отмечался 500 ms в `running` — Safety `release_all` и
`Stop("watchdog")`.

---

## 16. Тесты без живого стола

Интерфейсы, которые подменяются в unit-тестах:

```go
type Capturer interface {
    ListWindows() []WindowInfo
    ListMonitors() []MonitorInfo
    Grab(t Target) (Frame, error)
}
type Injector interface {
    Apply(op Op) error
    ReleaseAll() error
}
```

Обязательные тесты P0–P2:

1. Stop из `running` вызывает `ReleaseAll`, held пуст.
2. Pause/takeover очищает очередь Op.
3. Повторный Start → `pilot_busy`.
4. `ModelToScreen` на кадре 1280 при native 1920 и смещении монитора.
5. `mouse_rel` в режиме `ui` отвергается; в `realtime` abs-клик по HUD допустим после паузы `look`, abs и rel в одном тике нет.
6. Чёрный кадр три раза → `paused/black_frame`.
7. Опоздавший Decision со старым gen игнорируется.
8. Policy `script` проходит сценарий click → type без реального стола.
9. Кадр не появляется в тестовом логгере.

Живые тесты (`-tags live`) — отдельно, на машине с разрешением захвата, цель —
окно Блокнота / простое тестовое окно, не игра.

---

## 17. Порядок реализации по контракту

| Этап | Что кодировать | Контракт, который уже должен держаться |
|---|---|---|
| P0 | Runtime, состояния, HUD, Stop, `release_all`, ListWindows | §1, §3, §9 kill switch, §14 |
| P1 | Capture + Ring + Frame + превью | §4, §5 |
| P2 | Input `ui` + script Policy | §7 click/type/hotkey |
| P3 | Policy `vlm` + Observation | §6, §8 |
| P4 | Input `realtime` hold/look | §7 hold, §1 п.4 и п.10 |
| P5 | controller + редкий vlm | §8 `controller` |
| P6 | stream/голос | новый Policy, тот же Session/Input |

Пока P0 не отпускает клавиши после kill процесса (`defer` + `shutdown` + watchdog),
P1 не начинать.

---

## 18. Вне контракта первой версии

- Отдельный процесс-помощник с правами выше NotCursor.
- Скрытый захват, работа без HUD, инжект в чужой процесс.
- Обход античита.
- Запись сессии на диск «для датасета».
- Управление удалённым рабочим столом / другим ПК.
- Несколько одновременных целей.

Если позже понадобится helper-процесс (права macOS, изоляция хука) — фасад Runtime
не меняется, меняется только `Capturer`/`Injector`.
