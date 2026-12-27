# Discord Phoenix для Windows x64

Неофициальный установщик на основе [FamtyTG/DiscordPhoenix v1.1.0](https://github.com/FamtyTG/DiscordPhoenix/tree/v1.1.0). Интерфейс на русском языке. В этом репозитории только версия для Windows.

[Скачать DiscordPhoenixInstaller-fixed.exe](https://github.com/krazzer00/DiscordPhoenix-Windows/releases/latest/download/DiscordPhoenixInstaller-fixed.exe) · [Релизы и контрольные суммы](https://github.com/krazzer00/DiscordPhoenix-Windows/releases)

## Установка

1. Скачайте установщик из релиза. Файл без цифровой подписи. Для проверки SHA-256 выполните в PowerShell команду `Get-FileHash .\DiscordPhoenixInstaller-fixed.exe` и сравните результат с суммой в релизе.
2. Запустите установщик и проверьте параметры. **Чтобы сохранить обычный Discord, снимите галочку «Удалить старый Discord перед установкой». Она включена по умолчанию.**
3. Выберите папку и начните установку. Установщик скачает текущую сборку с серверов Discord, проверит SHA-256 архива и применит патчи при распаковке. Файлы клиента в релиз не входят.

Для установки из командной строки без удаления обычного Discord и без автозапуска используйте

```powershell
.\DiscordPhoenixInstaller-fixed.exe --cli --output "$env:LOCALAPPDATA\DiscordPhoenix"
```

Флаг `--no-experiments` отключает патч панели Experiments.

## Исправление для сборки 2.0.102043

Раньше патчер пропускал дату сборки после добавления `/stable` в строку релиза. Теперь он распознаёт оба префикса.

- `release/phoenix_desktop0.1.0-dev.`
- `release/phoenix_desktop/stable0.1.0-dev.`

Патчер вычисляет Unix-время по дате UTC, ищет совпадения в секции `.rdata` с допуском в две секунды и проверяет ссылки из `.text`. Если найден один подходящий адрес, патчер заменяет `commit_time` на `4102444800` (1 января 2100 года UTC). Если адресов несколько, установка останавливается до записи EXE. Если совпадений нет, установщик выводит предупреждение и продолжает без исправления срока действия.

Изменение проверено на копии EXE версии `2.0.102043`. Совместимость с будущими сборками зависит от структуры клиента.

## Сборка

Windows x64, Go 1.27.0 и PowerShell. Из корня репозитория выполните

```powershell
go test ./...
.\build.ps1
```

Результат сборки — `DiscordPhoenixInstaller-fixed.exe`.

## Авторы и лицензия

[MIT](LICENSE) © 2026 FamtyTG. Исходное исследование патчей — [Vendicated/DiscordPhoenixPatcher](https://github.com/Vendicated/DiscordPhoenixPatcher).
