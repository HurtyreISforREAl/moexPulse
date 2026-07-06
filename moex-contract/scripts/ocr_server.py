"""
EasyOCR FastAPI микросервис для извлечения текста из изображений.

Запуск:
    pip install -r requirements.txt
    uvicorn ocr_server:app --host 0.0.0.0 --port 5001

Переменные окружения:
    OCR_LANG        — языки через запятую (default: ru,en)
    OCR_GPU         — использовать GPU (default: false)
    OCR_LOG_LEVEL   — уровень логирования (default: info)
"""

import io
import logging
import os
import time
from contextlib import asynccontextmanager
from typing import Optional

import easyocr
import numpy as np
import uvicorn
from fastapi import FastAPI, File, Form, HTTPException, UploadFile
from fastapi.responses import JSONResponse
from PIL import Image

log_level = os.getenv("OCR_LOG_LEVEL", "info").upper()
logging.basicConfig(
    level=getattr(logging, log_level, logging.INFO),
    format="%(asctime)s [%(levelname)s] %(name)s: %(message)s",
)
logger = logging.getLogger("ocr_server")

OCR_LANG = os.getenv("OCR_LANG", "ru,en").split(",")
OCR_GPU = os.getenv("OCR_GPU", "false").lower() == "true"

reader: Optional[easyocr.Reader] = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    global reader
    logger.info("Инициализация EasyOCR reader, языки: %s, GPU: %s", OCR_LANG, OCR_GPU)
    start = time.time()
    reader = easyocr.Reader(OCR_LANG, gpu=OCR_GPU)
    logger.info("EasyOCR reader готов за %.2f сек", time.time() - start)
    yield
    logger.info("EasyOCR сервис остановлен")


app = FastAPI(
    title="EasyOCR Service",
    description="Микросервис OCR для извлечения русскоязычного текста",
    version="1.0.0",
    lifespan=lifespan,
)


@app.get("/health")
async def health():
    return {"status": "ok", "service": "easyocr", "languages": OCR_LANG, "gpu": OCR_GPU}


@app.post("/ocr")
async def ocr(
    file: UploadFile = File(...),
    lang: str = Form(default="ru,en"),
):
    global reader

    if reader is None:
        raise HTTPException(status_code=503, detail="OCR reader не инициализирован")

    allowed_types = {"image/png", "image/jpeg", "image/jpg", "image/tiff", "image/bmp"}
    if file.content_type and file.content_type not in allowed_types:
        raise HTTPException(
            status_code=415,
            detail=f"Неподдерживаемый тип: {file.content_type}",
        )

    try:
        content = await file.read()
        if not content:
            raise HTTPException(status_code=400, detail="Файл пустой")
    except Exception as e:
        raise HTTPException(status_code=400, detail=f"Ошибка чтения файла: {e}")

    try:
        image = Image.open(io.BytesIO(content)).convert("RGB")
        image_np = np.array(image)
    except Exception as e:
        raise HTTPException(status_code=422, detail=f"Не удалось декодировать изображение: {e}")

    logger.info("OCR запрос: файл=%s, размер=%dx%d, языки=%s (из старта; lang=%r игнорируется)",
        file.filename, image_np.shape[1], image_np.shape[0], OCR_LANG, lang)

    start = time.time()
    try:
        results = reader.readtext(image_np, detail=1, paragraph=False)
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Ошибка OCR: {e}")

    elapsed = time.time() - start

    blocks = []
    texts = []
    confidences = []

    for bbox, text, conf in results:
        if text.strip():
            blocks.append({
                "text": text.strip(),
                "confidence": round(float(conf), 4),
                "bbox": [[round(float(x), 1), round(float(y), 1)] for x, y in bbox],
            })
            texts.append(text.strip())
            confidences.append(float(conf))

    return JSONResponse(content={
        "text": "\n".join(texts),
        "confidence": round(sum(confidences) / len(confidences), 4) if confidences else 0.0,
        "blocks": blocks,
        "elapsed_sec": round(elapsed, 3),
    })


if __name__ == "__main__":
    uvicorn.run(
        "ocr_server:app",
        host="0.0.0.0",
        port=int(os.getenv("OCR_PORT", "5001")),
        log_level=log_level.lower(),
        reload=False,
    )