**Задача:**
- Упаковывать файлы по маскам в архив `.tar.gz` и (опционально) заливать
на сервер по SSH (SFTP).
- Скачивать архивы по SSH и распаковывать их локально.
- Конфигурации: JSON или YAML.

**CLI:**
```
pm create ./packet.json [флаги SSH]
pm update ./packages.json [флаги SSH]
```

## Установка
```
go 1.24+

# клонируйте проект, затем
make build
# или
go build ./cmd/pm
```

## Примеры
```
# Создать архив и загрузить его на сервер по SSH
pm create ./examples/packet.json \
--ssh-host 203.0.113.10:22 \
--ssh-user deploy \
--ssh-key ~/.ssh/id_rsa \
--remote-dir /var/pm


# Обновить (скачать и распаковать нужные пакеты по версиям)
pm update ./examples/packages.json \
--ssh-host 203.0.113.10:22 \
--ssh-user deploy \
--ssh-key ~/.ssh/id_rsa \
--remote-dir /var/pm \
--out ./vendor
```

## Форматы конфигов
### packet.json (для `create`)

```json
{
    "name": "packet-1",
    "ver": "1.10",
    "targets": [
        "./archive_this1/*.txt",
        {"path": "./archive_this2/*", "exclude": "*.tmp"}
    ],
    "packets": [
        {"name": "packet-3", "ver": "<=2.0"}
    ]
}
```

### packages.json (для `update`)
```json
{
    "packages": [
        {"name": "packet-1", "ver": ">=1.10"},
        {"name": "packet-2"},
        {"name": "packet-3", "ver": "<=1.10"}
    ]
}
```

YAML-аналогичные структуры поддерживаются автоматически.
## Флаги SSH
- `--ssh-host` (например, `example.com:22`)
- `--ssh-user` (логин)
- `--ssh-pass` (пароль, если не используете ключ)
- `--ssh-key` (путь к приватному ключу RSA/ED25519)
- `--remote-dir` (каталог на удалённом сервере)


## Безопасность
- Ключи читаются из файла, пароль можно передавать флагом или через
переменную окружения `PM_SSH_PASS`.