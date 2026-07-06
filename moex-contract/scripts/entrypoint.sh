#!/bin/sh
set -e

echo "[entrypoint] Запуск EasyOCR сервиса на порту 5001..."
python3 /app/ocr_server.py &
OCR_PID=$!

echo "[entrypoint] Запуск Go-сервера на порту 8080..."
/app/server &
GO_PID=$!

trap 'kill "$OCR_PID" "$GO_PID" 2>/dev/null; exit 0' TERM INT

while kill -0 "$OCR_PID" 2>/dev/null && kill -0 "$GO_PID" 2>/dev/null; do
  sleep 2
done

echo "[entrypoint] Один из процессов завершился — останавливаем контейнер"
kill "$OCR_PID" "$GO_PID" 2>/dev/null || true
exit 1