# ОС UNIX, лабораторная №5: блочное устройство, имитатор `/dev/zero`

Модуль ядра Linux создаёт блочное устройство `/dev/zeroblk` размером 16 МиБ,
работающее только на чтение и заполняющее буферы запросов нулями без выделения
памяти под хранение данных.

Запросы обрабатываются синхронно через очередь `blk-mq` (`zeroblk_queue_rq`):
операции чтения (`REQ_OP_READ`) обнуляют все сегменты запроса (`rq_for_each_segment`),
а любые прочие операции отклоняются с кодом `BLK_STS_NOTSUPP`. Диск дополнительно
помечен только для чтения через `set_disk_ro()`.

## Сборка и проверка

Нужны Linux с поддержкой модулей и заголовки запущенного ядра (`uname -r`).
Команды выполняются из каталога `labs/os_unix/lab5_zero_block`.

```sh
make
sudo insmod ./zeroblk.ko
lsblk /dev/zeroblk
sudo dd if=/dev/zeroblk bs=512 count=4 status=none | od -tx1
```

Проверка чтения всего устройства (16 МиБ = 16777216 байт) и прямого чтения (`O_DIRECT`):

```sh
sudo dd if=/dev/zeroblk bs=1M status=none | wc -c
sudo dd if=/dev/zeroblk bs=4096 count=1 iflag=direct status=none | od -tx1
```

Проверка отказа в записи (должна завершиться ошибкой):

```sh
sudo dd if=/dev/urandom of=/dev/zeroblk bs=512 count=1
```

Выгрузка модуля и проверка журнала ядра:

```sh
sudo rmmod zeroblk
test ! -e /dev/zeroblk
sudo dmesg | grep -F 'zeroblk:' | tail -n 4
```
