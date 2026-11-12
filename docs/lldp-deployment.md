<!-- Created by nc.ai 1.2.2 on new-admin-pc 2026-11-12 14:43:45 -->
<!-- Created by nc.ai 1.2.2 on new-admin-pc 2026-11-12 -->

# LLDP на клиентских машинах (NetLynx)

LLDP нужен на клиентах для дополнительных удобств сервиса NetLynx. Пакет —
`WinLLDPService-x64.msi` (WinLLDPService 17.10.20.2236, x64).

## Что было и почему не работало

GPO **«Install LLDP agent»** (`{49FA48AF-E923-4D11-8917-57123476DF48}`, линк на корне домена)
публиковала MSI через **Software Installation** с источником `\\b26\NETLOGON\lldp\`. Путь
недоступен для клиентов, пакет не установлен — и на каждом `gpupdate /force` CSE Software
Installation уходил в мёртвый источник (событие 8016), из-за чего `gpupdate` висел минутами.

Исправление источника «по-правильному» (GPMC → Software Installation → Properties → change source)
сделать из сессии не удалось: GPO хранит пакет в бинарном `.aas` (`IXOS`), а GPMC-командлеты
(`Get-GPO`, `Set-GPPermissions`) отдают **Access Denied**, потому что доступ к SYSVOL по SMB
у доменной учётки отфильтрован (локально NTFS читается, шаровой ACL — нет).

## Что сделано

1. Старая GPO переведена в «computer-side disabled» (AD `flags`: `0` → `2`) — зависания
   `gpupdate` прекратились (`/force` стал 8 с вместо 5+ минут).
2. На шаре HEAP создана папка `\\heap\Soft\dc-shares\lldp\` и скопирован `WinLLDPService-x64.msi`
   (700416 байт). На `dc-shares` выдан NTFS-доступ `B26\Компьютеры домена: ReadAndExecute`.
3. Создана новая GPO **«Install LLDP agent (heap share)»** (`{2584B3A1-5C65-408A-B209-F30E1964B84D}`),
   линк на корне домена (order 2). Внутри — startup script
   `Machine\Scripts\Startup\install-lldp.cmd`, который ставит MSI с шары:

   ```bat
   @echo off
   sc query WinLLDPService >nul 2>&1 && exit /b 0
   if not exist "\\heap\Soft\dc-shares\lldp\WinLLDPService-x64.msi" exit /b 0
   msiexec /i "\\heap\Soft\dc-shares\lldp\WinLLDPService-x64.msi" /qn /norestart
   ```

   Ставится при **загрузке** (startup script), а не при `gpupdate`.

## Что осталось (без этого LLDP не установится)

1. **Доступ к шаре HEAP с серверов/клиентов.** С DC и с HP-SERV `net view \\heap` даёт
   «Системная ошибка 5 / путь не существует», то есть клиенты MSI прочитать не смогут.
   Нужно на стороне HEAP разрешить чтение для `Domain Computers` (или `Domain Users`) на
   `Soft\dc-shares` — и на уровне NTFS, и на уровне SMB-шары.
2. **Права на новую GPO.** `Set-GPPermissions` из сессии отдаёт Access Denied, поэтому
   фильтрация безопасности не выставлена: в GPMC нужно добавить
   `Authenticated Users` → **Read + Apply group policy**. Пока этого нет, GPO не применяется
   (в `gpresult` её не видно).
3. Проверить на одном клиенте: перезагрузка → `sc query WinLLDPService` → служба есть.

## Как откатить

- Вернуть старую GPO: AD `flags` = `0` (но тогда вернётся зависание `gpupdate`).
- Удалить новую GPO: снять линк с корня домена и удалить объект
  `CN={2584B3A1-5C65-408A-B209-F30E1964B84D},CN=Policies,CN=System,DC=b26,DC=kalinamall,DC=ru`
  вместе с папкой `C:\Windows\SYSVOL\domain\Policies\{2584B3A1-...}`.
