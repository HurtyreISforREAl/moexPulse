# MOEX Contract OCR Microservice

Go-микросервис для извлечения структурированных данных из договоров (PDF и изображения)
через локальный OCR (EasyOCR) и LLM (Ollama / qwen2.5:7b). В образ вшит веб-интерфейс
(рабочая версия формы) — после запуска он доступен на **http://localhost:8080/**.

> ⚠️ **Обязательный шаг перед первым договором:** загрузить модель Ollama
> (`docker exec -it moex-ollama ollama pull qwen2.5:7b`, ~4.7 ГБ). Без неё стек
> поднимется, но обработка договора завершится ошибкой «model not found». См. шаг 3.
>
> 🖥 **Веб-интерфейс:** откройте **http://localhost:8080/** — загрузка договора,
> распознавание и предзаполненная форма прямо в браузере (curl-примеры ниже — для API).
>
> ⏱ На CPU обработка одного договора занимает несколько минут (LLM — узкое место).

## Быстрый старт

### 1. Клонировать репозиторий

```bash
git clone https://github.com/team/moex-contract.git
cd moex-contract
```

### 2. Собрать и запустить сервисы

```bash
docker-compose up --build -d
```

### 3. Загрузить модель Ollama (один раз)

```bash
docker exec -it moex-ollama ollama pull qwen2.5:7b
```

Загрузка ~4.7 ГБ, занимает 5–15 минут в зависимости от канала.

### 4. Дождаться готовности всех сервисов

```bash
docker-compose ps
# Все три сервиса должны быть healthy
```

### 5. Открыть веб-интерфейс (рекомендуемый путь)

Откройте в браузере **http://localhost:8080/** — перетащите договор (PDF/JPG/PNG),
дождитесь распознавания, проверьте предзаполненную форму. Шаги 6–7 ниже — то же самое
через API напрямую (curl), если интерфейс не нужен.

### 5а. Проверить здоровье сервисов

```bash
# OCR
curl http://localhost:5001/health

# Ollama
curl http://localhost:11434/api/tags

# Go-сервер (connect-go не имеет /health, проверяем через process)
docker logs moex-go | tail -5
```

### 6. Отправить договор на обработку

```bash
# Кодируем файл в base64 и отправляем
FILE_B64=$(base64 -w0 /path/to/contract.pdf)

curl -s -X POST http://localhost:8080/moex.contract.v1.ContractProcessor/Process \
  -H "Content-Type: application/json" \
  -d "{
    \"file_content\": \"${FILE_B64}\",
    \"filename\": \"contract.pdf\",
    \"content_type\": \"application/pdf\"
  }" | jq .
```

Ответ содержит `session_id` и статус `PROCESS_STATUS_PENDING`.

### 7. Получить результат по session_id

```bash
curl -s -X POST http://localhost:8080/moex.contract.v1.ContractProcessor/GetSession \
  -H "Content-Type: application/json" \
  -d '{"session_id": "ВАШ_SESSION_ID"}' | jq .
```

Повторяйте запрос, пока `status` не станет `PROCESS_STATUS_SUCCESS` или `PROCESS_STATUS_ERROR`.

### 8. Остановить сервисы

```bash
docker-compose down
```

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---|---|
| `SERVER_PORT` | `8080` | Порт Go-сервера |
| `OLLAMA_BASE_URL` | `http://localhost:11434` | URL Ollama |
| `OLLAMA_MODEL` | `qwen2.5:7b` | Модель LLM |
| `OLLAMA_TIMEOUT` | `120s` | Таймаут LLM |
| `OCR_BASE_URL` | `http://localhost:5001` | URL EasyOCR |
| `OCR_TIMEOUT` | `60s` | Таймаут OCR |
| `SESSION_TTL` | `60m` | Время жизни сессии |