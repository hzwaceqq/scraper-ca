# Scraper CA in Telegram

Мониторинг Telegram-каналов от коллеров, инфлов и т.д, для обнаружения токенов в сетях Solana и BSC, с автоматической отправкой в трейд ботов.


#### Основные возможности

- Поддержка блокчейнов (Solana, BSC)
- Защита от дубликатов
- Управление через телеграм бота
- Уведомления об обнаружении токенов
- Поддержка ссылок (DexScreener)

#### Основные команды бота:
- `/start` - Инструкция по работе
- `/list` - Список отслеживаемых каналов
- `/add [ID]` - Добавить источник
- `/remove [ID]` - Удалить источник из мониторинга


## Установка
#### 1. Клонируйте репозиторий:
```bash
git clone https://github.com/hzwaceqq/ScraperCA.git
cd ScraperCA
```
#### 2. Установите зависимости:
```bash
go mod download
```
#### 3. Настройте конфиг:
```bash
cp config.example.yaml config.yaml
```
#### 4. Соберите проект:
```bash
go build -o scrapca.exe cmd/main.go
```
#### 5. Запустите .exe файл
```bash
scrapca.exe
```

## Конфигурация
```yaml
telegram:
  api_id: 123456
  api_hash: "your_api_hash"
  bot_token: "bot:your_token"
  trade_bots:
    solana: "@TradeBot"
    bsc: "@BSC_Trader"
database:
  path: "sources.db"
debug: true
```

##

[@whywace](https://t.me/whywace)