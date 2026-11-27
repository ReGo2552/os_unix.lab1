# ОС, лабораторная №3. Модуль ядра Linux и `/proc`

Модуль создаёт `/proc/tsulab` для чтения размера страницы памяти в байтах.
При загрузке и выгрузке он пишет сообщения в журнал ядра, а при выгрузке
также удаляет файл из `/proc`.

## Сборка и проверка

Нужны Linux с поддержкой модулей и заголовки запущенного ядра (`uname -r`).
Команды выполняются из каталога `os_lab3_proc`.

```sh
make
sudo insmod ./tsulab.ko
cat /proc/tsulab
sudo rmmod tsulab
test ! -e /proc/tsulab
sudo dmesg | grep -F 'Tomsk State University' | tail -n 2
```

Пример содержимого файла на системе со страницами по 4096 байт:

```text
Page size: 4096 bytes
```

Ожидаемые сообщения в журнале ядра:

```text
Welcome to the Tomsk State University
Tomsk State University forever!
```
