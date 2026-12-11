# Переход на подписанные пакеты

> Перевод [signed-packages.md](../signed-packages.md) на коммит `4e98db3`. Если перевод расходится с английской версией, верна английская.

Пакеты `tele` для Linux подписаны, а его репозитории теперь подключаются так, чтобы менеджер пакетов их проверял.
Репозиторий, подключённый по README до 2.1.7, велит менеджеру пакетов ставить всё, что он отдаёт, вообще без проверки.
Такая строка перестанет работать в одном из следующих релизов, когда старые репозитории уберут.

`tele` 2.1.7 при запуске ищет такую строку и, если находит, один раз говорит, в каком она файле.
Замените её, как описано ниже для вашего менеджера пакетов.

<a id="the-signing-key"></a>
## Ключ подписи

Пакеты и репозитории подписаны этим ключом:

```text
746A 3203 DFCA 9ADC 057D  9AE6 B602 55C5 7AA7 34BA
tele release signing
```

Он лежит в репозитории как [`keys/tele.asc`](../../keys/tele.asc).
Пакет для Alpine подписан отдельным ключом RSA, [`keys/tele.rsa.pub`](../../keys/tele.rsa.pub).

<a id="apt---debian-ubuntu-mint"></a>
## apt: Debian, Ubuntu, Mint

```sh
sudo install -d -m 755 /etc/apt/keyrings
curl -fsSL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc \
  | sudo tee /etc/apt/keyrings/tele.asc > /dev/null
echo 'deb [signed-by=/etc/apt/keyrings/tele.asc] https://apt.fury.io/sorokin-vladimir/ * *' \
  | sudo tee /etc/apt/sources.list.d/tele.list > /dev/null
sudo chmod 644 /etc/apt/keyrings/tele.asc /etc/apt/sources.list.d/tele.list
sudo apt update
```

Эти команды перезаписывают `/etc/apt/sources.list.d/tele.list`.
Если `tele` назвал другой файл, например `/etc/apt/sources.list` или файл `.sources`, оставленный `apt modernize-sources`, удалите из него старую запись для `apt.fury.io/sorokin-vladimir`: с двумя записями для одного репозитория, подписанными разными ключами, apt не запускается.

<a id="dnf---fedora-rhel"></a>
## dnf: Fedora, RHEL

```sh
sudo tee /etc/yum.repos.d/tele.repo > /dev/null <<'EOF'
[tele]
name=tele
baseurl=https://yum.fury.io/sorokin-vladimir/
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc
EOF
sudo chmod 644 /etc/yum.repos.d/tele.repo
sudo dnf upgrade --refresh tele
```

dnf один раз спросит, импортировать ли ключ: проверьте, что он показывает отпечаток, указанный выше.

<a id="zypper---opensuse"></a>
## zypper: openSUSE

zypper читает репозитории из `/etc/zypp/repos.d`, а не из `/etc/yum.repos.d`, куда клал файл старый README: если вы делали по нему, zypper этим репозиторием не пользовался.

```sh
sudo tee /etc/zypp/repos.d/tele.repo > /dev/null <<'EOF'
[tele]
name=tele
baseurl=https://yum.fury.io/sorokin-vladimir/
type=rpm-md
enabled=1
autorefresh=1
gpgcheck=1
repo_gpgcheck=1
pkg_gpgcheck=1
gpgkey=https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc
EOF
sudo chmod 644 /etc/zypp/repos.d/tele.repo
sudo zypper refresh && sudo zypper install tele
```

zypper один раз спросит, доверять ли ключу: проверьте, что он показывает отпечаток, указанный выше.

<a id="apk---alpine"></a>
## apk: Alpine

Репозиторий для Alpine уходит: apk проверяет репозиторий только по его индексу, а хостинг репозиториев `tele` индекс не подписывает.
Вместо этого `tele` ставится из подписанного файла пакета.
Удалите строку с `alpine.fury.io/sorokin-vladimir` из `/etc/apk/repositories` и выполните:

```sh
sudo curl -fsSL -o /etc/apk/keys/tele.rsa.pub \
  https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.rsa.pub
v=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/sorokin-vladimir/tele/releases/latest)
v=${v##*/v}
curl -fsSLO "https://github.com/sorokin-vladimir/tele/releases/download/v$v/tele_${v}_$(uname -m).apk"
sudo apk add "./tele_${v}_$(uname -m).apk"
```

Если подпись файла не сходится с ключом, apk его не поставит.
Чтобы обновиться, выполните последние четыре строки ещё раз.

<a id="when-tele-could-not-read-the-file"></a>
## Если tele не смог прочитать файл

При umask `077` команды старого README оставляли файл репозитория читаемым только для root, и тогда `tele` не может понять, есть ли в нём старая строка.
Посмотрите сами:

```sh
sudo cat /etc/apt/sources.list.d/tele.list   # or the file tele named
```

Если в нём есть `trusted=yes` или `gpgcheck=0`, замените его, как описано выше.
Если там уже `signed-by=` или `gpgcheck=1`, делать ничего не нужно.
