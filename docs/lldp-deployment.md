<!-- Edited by nc.ai 1.2.2 on new-admin-pc 2026-11-12 14:54:28 -->
<!-- Created by nc.ai 1.2.2 on new-admin-pc 2026-11-12 -->

# LLDP на клиентских машинах (NetLynx)

Пакет — `WinLLDPService-x64.msi` (WinLLDPService 17.10.20.2236, x64).

## Шара для политик

`\\heap.kalinamall.ru\dc-share` (HEAP, Synology; описание «Share for domain policies»).

| Кто | Права |
|---|---|
| Администраторы домена | чтение/запись |
| `B26\Компьютеры домена` | только чтение |

Пакет положен в корень шары: `\\heap.kalinamall.ru\dc-share\WinLLDPService-x64.msi` (700416 байт).
Ошибочно созданная на `\\heap\Soft\dc-shares` папка удалена.

## Что было и почему не работало

GPO **«Install LLDP agent»** (`{49FA48AF-…}`) публиковала MSI через **Software Installation** с
источником `\\b26\NETLOGON\lldp\`, который клиентам недоступен и пакет не установлен. На каждом
`gpupdate /force` CSE Software Installation уходил в мёртвый источник (событие 8016) — `gpupdate`
висел минутами, дочерние `svchost` жгли CPU.

Перевести её на новую шару программно нельзя: источник пакета лежит в бинарном `.aas` (формат IXOS),
а GPMC-командлеты (`Get-GPO`, `Set-GPPermissions`) отдают Access Denied — доступ к SYSVOL по SMB
у доменной учётки отфильтрован (локально NTFS читается, шаровой ACL — нет).

## Что сделано

1. Старая GPO — «computer-side disabled» (AD `flags`: `0` → `2`). `gpupdate /force` на HP-SERV:
   **8 секунд** вместо 5+ минут.
2. Создана GPO **«Install LLDP agent (heap share)»** (`{2584B3A1-5C65-408A-B209-F30E1964B84D}`),
   линк на корне домена (order 2), GPT version 2. Внутри startup script
   `Machine\Scripts\Startup\install-lldp.cmd`:

   ```bat
   @echo off
   sc query WinLLDPService >nul 2>&1 && exit /b 0
   if not exist "\\heap.kalinamall.ru\dc-share\WinLLDPService-x64.msi" exit /b 0
   msiexec /i "\\heap.kalinamall.ru\dc-share\WinLLDPService-x64.msi" /qn /norestart
   ```

   Установка — при **загрузке** (startup script), не по `gpupdate`.

## Блокеры (без них LLDP не встанет)

1. **Клиенты не аутентифицируются на HEAP.** С HP-SERV `TCP 445` открыт, но
   `Get-ChildItem \\heap.kalinamall.ru\dc-share` → «путь не существует». С админского ПК шара
   работает (вероятно, за счёт уже открытой SMB-сессии). Значит проблема на стороне HEAP:
   доменная аутентификация/SMB для членских машин, SPN, или сетевые ограничения.
2. **Права на новую GPO не выставлены.** `Set-GPPermissions` → Access Denied, чтение
   `ntSecurityDescriptor` через ADSI возвращает пустой список ACE. Нужно в GPMC:
   **Delegation → Authenticated Users → Read + Apply group policy**. Пока этого нет, GPO не
   применяется (в `gpresult` её нет).

## Проверка после устранения блокеров

```powershell
gpupdate /target:computer /force
cmd /c "gpresult /r /scope:computer" | findstr /i "heap share"
# затем перезагрузка клиента и:
sc query WinLLDPService
```

## Как откатить

- Вернуть старую GPO: AD `flags` = `0` (вернётся зависание `gpupdate` — сначала починить источник).
- Удалить новую GPO: снять линк с корня домена и удалить объект
  `CN={2584B3A1-5C65-408A-B209-F30E1964B84D},CN=Policies,CN=System,DC=b26,DC=kalinamall,DC=ru`
  вместе с папкой `C:\Windows\SYSVOL\domain\Policies\{2584B3A1-…}`.
