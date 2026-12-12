# lab4_scalable_service

Лабораторная работа №4: горизонтально масштабируемый сервис на Go и Kafka.

В сервисе три типа контейнеров:
- `kafka` (`apache/kafka:4.2.2`, KRaft) с `KAFKA_NUM_PARTITIONS=12`;
- `manager` (HTTP API на `127.0.0.1:8080`): принимает задачи (`POST /tasks`), отправляет их в топик `tasks` по кругу (`RoundRobinPartitioner`) и собирает ответы из `results` (`GET /stats`, `GET /results`);
- `worker` (общий образ, по умолчанию 3 реплики): реплики состоят в одной consumer group `workers`, считают SHA-256 от текста задачи, пишут результат со своим `hostname` в `results` и фиксируют offset.

## Запуск

Из каталога `labs/os_unix/lab4_scalable_service`:

```sh
docker compose up -d --build
docker compose ps
```

Отправка задач и просмотр балансировки:

```sh
curl -X POST -d 'hello unix' http://127.0.0.1:8080/tasks
curl -X POST 'http://127.0.0.1:8080/tasks?n=12'
curl http://127.0.0.1:8080/stats
curl http://127.0.0.1:8080/results
```

Масштабирование воркеров на лету:

```sh
docker compose up -d --scale worker=6
curl -X POST 'http://127.0.0.1:8080/tasks?n=12'
curl http://127.0.0.1:8080/stats
```

Остановка и очистка:

```sh
docker compose down -v
```
