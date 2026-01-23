import asyncio
import random
import httpx
from fastapi import FastAPI, BackgroundTasks, HTTPException
from pydantic import BaseModel
import logging

# Настройка логирования
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

app = FastAPI()

# КОНФИГУРАЦИЯ
# Адрес твоего Go-бэкенда. Если запускаешь в Docker, используй http://host.docker.internal:8080
GO_CALLBACK_URL = "http://localhost:8080/api/order/{}/result"
AUTH_TOKEN = "secret_token_12345678"

class CalculationRequest(BaseModel):
    order_id: int

async def perform_long_calculation(order_id: int):
    try:
        delay = random.randint(5, 10)
        logger.info(f"Order {order_id}: Starting calculation (delay {delay}s)...")
        await asyncio.sleep(delay)
        
        value = round((random.uniform(10.0, 50.0) + delay) * 1.5, 2)

        async with httpx.AsyncClient() as client:
            callback_url = GO_CALLBACK_URL.format(order_id)
            headers = {"Internal-Auth": AUTH_TOKEN}
            payload = {"calculated_value": value}
            
            logger.info(f"Order {order_id}: Sending result {value} to {callback_url}")
            response = await client.put(callback_url, json=payload, headers=headers)
            
            if response.status_code == 200:
                logger.info(f"Order {order_id}: Success!")
            else:
                logger.error(f"Order {order_id}: Failed with status {response.status_code}")

    except Exception as e:
        logger.error(f"Order {order_id}: Error occurred: {e}")

@app.post("/api/calculate/")
async def calculate_endpoint(req: CalculationRequest, background_tasks: BackgroundTasks):
    background_tasks.add_task(perform_long_calculation, req.order_id)
    return {"status": "processing", "message": "Calculation started in background"}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
