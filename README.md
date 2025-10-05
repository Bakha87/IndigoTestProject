# Indigo Test Project

## Описание

Сервис для обработки агрегированных данных:

* Получает пакеты данных от продюсера
* Вычисляет максимальное значение в пакете
* Сохраняет данные в PostgreSQL
* Предоставляет REST и gRPC API для получения агрегаций

## Запуск через Docker Compose

1. Склонируйте репозиторий и перейдите в него:

```bash
git clone <repo_url>
cd IndigoTestProject
```

2. Убедитесь, что Docker и Docker Compose установлены.

3. Запустите сервис и PostgreSQL:

```bash
docker-compose up -d
```

4. Проверьте состояние контейнеров:

```bash
docker-compose ps
```

Контейнеры:

* `postgres15` — PostgreSQL, порт 5432
* `indigo_app` — сервис (HTTP:8080, gRPC:5301)
* `migrate` — выполняет миграции базы данных

5. При необходимости можно посмотреть логи сервиса:

```bash
docker-compose logs -f indigo_app
```

## REST API

### Получение агрегаций

**Endpoint:**

```
GET /api/v1/aggregations
```

**Пример запроса с `curl`:**

```bash
curl --location 'http://localhost:8080/api/v1/aggregations?id=7374843d-0893-4ad1-885f-06b1d9a1531b&from=2025-10-03&to=2025-10-04'
```

**Пример успешного ответа:**

```json
{
  "status": "success",
  "data": [
    {
      "id": "7374843d-0893-4ad1-885f-06b1d9a1531b",
      "packet_date": "2025-10-03T19:32:42.960702+05:00",
      "max_value": 983,
      "values": []
    }
  ]
}
```

## gRPC API

* gRPC сервис доступен на порту `5301`.
* Используется proto-файл `internal/proto/aggregation_data.proto`.
* Пример запроса к gRPC через Go:

```go
conn, err := grpc.Dial("localhost:5301", grpc.WithInsecure())
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

client := proto.NewAggregationServiceClient(conn)
resp, err := client.GetAggregations(context.Background(), &proto.GetAggregationsRequest{
    Id:   "7374843d-0893-4ad1-885f-06b1d9a1531b",
    From: timestamppb.New(time.Date(2025, 10, 3, 0, 0, 0, 0, time.UTC)),
    To:   timestamppb.New(time.Date(2025, 10, 4, 0, 0, 0, 0, time.UTC)),
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp.Data)
```

> 💡 Для gRPC можно использовать инструменты `grpcurl` или Postman с поддержкой gRPC.
