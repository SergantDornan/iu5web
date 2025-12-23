import time
import random
import requests
from concurrent import futures
from rest_framework.decorators import api_view
from rest_framework.response import Response
from rest_framework import status

# URL вашего Go-бэкенда (убедитесь, что порт совпадает, обычно 8080)
GO_SERVICE_URL = "http://localhost:8080/api/order/{}/result"
AUTH_TOKEN = "secret_token_12345678"  # 8 байт псевдо-токен

executor = futures.ThreadPoolExecutor(max_workers=1)

def long_calculation_task(order_id):
    # Имитация вычислений 5-10 секунд [file:4]
    delay = random.randint(5, 10)
    time.sleep(delay)
    
    # Расчет случайного значения или по формуле
    calculated_value = round(random.uniform(10.0, 100.0), 2)
    
    # Обратный вызов (Callback) в Go сервис
    url = GO_SERVICE_URL.format(order_id)
    headers = {"Internal-Auth": AUTH_TOKEN}
    data = {"calculated_value": calculated_value}
    
    try:
        requests.put(url, json=data, headers=headers)
        print(f"Callback sent for order {order_id}: {calculated_value}")
    except Exception as e:
        print(f"Failed to send callback: {e}")

@api_view(['POST'])
def calculate_view(request):
    # Принимаем ID заявки для обработки
    order_id = request.data.get('order_id')
    if not order_id:
        return Response({"error": "No order_id"}, status=status.HTTP_400_BAD_REQUEST)
    
    # Запускаем задачу в фоне
    executor.submit(long_calculation_task, order_id)
    
    return Response({"status": "processing"}, status=status.HTTP_200_OK)
