# WebApp Gateway

REST API-шлюз для работы с виртуальными сетевыми элементами BNET-SP.

## Функциональность

- **REST API** для CRUD операций с виртуальными сетевыми элементами
- **WebSocket** для real-time уведомлений об изменениях
- **Интеграция с NATS** для получения событий от core-сервиса
- **gRPC клиент** для взаимодействия с core-сервисом

## API Endpoints

### Виртуальные сетевые элементы

- `POST /api/v1/ne/virtual` - Создать виртуальный сетевой элемент
- `PUT /api/v1/ne/virtual/{id}` - Обновить виртуальный сетевой элемент
- `DELETE /api/v1/ne/virtual/{id}` - Удалить виртуальный сетевой элемент
- `GET /api/v1/ne/{id}` - Получить информацию о сетевом элементе (включая виртуальные)

### WebSocket

- `WS /ws` - WebSocket соединение для получения real-time уведомлений

#### Подписка на топики

Отправьте сообщение в формате JSON:
```json
{
  "topic": "subscribe",
  "payload": "topology.updated"
}
```

Доступные топики:
- `topology.updated` - обновления топологии
- `tree.updated` - обновления дерева элементов
- `reporting.updated` - обновления отчётности

## Переменные окружения

- `GRPC_ADDR` - адрес gRPC сервера core-сервиса (по умолчанию: `localhost:50051`)
- `NATS_URL` - URL NATS брокера (по умолчанию: `nats://localhost:4222`)
- `HTTP_ADDR` - адрес HTTP сервера (по умолчанию: `:8080`)

## Запуск

```bash
go run ./cmd/gateway
```

Или скомпилировать:

```bash
go build -o gateway ./cmd/gateway
./gateway
```

## Примеры запросов

### Создание виртуального элемента

```bash
curl -X POST http://localhost:8080/api/v1/ne/virtual \
  -H "Content-Type: application/json" \
  -d '{
    "element": {
      "name": "Virtual Router 1",
      "type": "router",
      "vendor": "Cisco",
      "model": "ASR-9000",
      "ip_address": "10.0.0.1",
      "interfaces": [
        {
          "name": "GigabitEthernet0/0/0",
          "type": "Ethernet",
          "bandwidth_mbps": 1000,
          "mtu": 1500
        }
      ]
    }
  }'
```

### Получение элемента

```bash
curl http://localhost:8080/api/v1/ne/{id}
```

### WebSocket подключение

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  console.log('Topic:', message.topic);
  console.log('Payload:', message.payload);
};

// Подписка на топик
ws.send(JSON.stringify({
  topic: 'subscribe',
  payload: 'topology.updated'
}));
```

