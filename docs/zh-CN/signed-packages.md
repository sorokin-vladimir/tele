# 改用签名的软件包

> 本文译自 [signed-packages.md](../signed-packages.md)，对应提交 `4e98db3`。译文与英文版不一致时，以英文版为准。本译文尚未经过母语者审校。如果发现翻译错误，欢迎[提交 issue](https://github.com/sorokin-vladimir/tele/issues)。

`tele` 的 Linux 软件包已经签名，它的软件源现在也按让软件包管理器检查签名的方式添加。按 2.1.7 之前的 README 添加的软件源，会让软件包管理器不做任何检查，软件源提供什么就安装什么。等旧软件源下线后，这样的配置行会在之后的某个版本中失效。

`tele` 2.1.7 启动时会查找这样的配置行，找到后会提示一次它在哪个文件里。请按下面对应软件包管理器的说明替换它。

<a id="the-signing-key"></a>
## 签名密钥

软件包和软件源用这个密钥签名：

```text
746A 3203 DFCA 9ADC 057D  9AE6 B602 55C5 7AA7 34BA
tele release signing
```

它在仓库中的位置是 [`keys/tele.asc`](../../keys/tele.asc)。Alpine 软件包用单独的 RSA 密钥签名：[`keys/tele.rsa.pub`](../../keys/tele.rsa.pub)。

<a id="apt---debian-ubuntu-mint"></a>
## apt：Debian、Ubuntu、Mint

```sh
sudo install -d -m 755 /etc/apt/keyrings
curl -fsSL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc \
  | sudo tee /etc/apt/keyrings/tele.asc > /dev/null
echo 'deb [signed-by=/etc/apt/keyrings/tele.asc] https://apt.fury.io/sorokin-vladimir/ * *' \
  | sudo tee /etc/apt/sources.list.d/tele.list > /dev/null
sudo chmod 644 /etc/apt/keyrings/tele.asc /etc/apt/sources.list.d/tele.list
sudo apt update
```

这些命令会覆盖 `/etc/apt/sources.list.d/tele.list`。如果 `tele` 提示的是别的文件，例如 `/etc/apt/sources.list` 或 `apt modernize-sources` 留下的 `.sources` 文件，请从中删除 `apt.fury.io/sorokin-vladimir` 的旧条目：同一个软件源有两个用不同密钥签名的条目时，apt 会拒绝运行。

<a id="dnf---fedora-rhel"></a>
## dnf：Fedora、RHEL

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

dnf 会询问一次是否导入密钥：请确认它显示的指纹与上面的一致。

<a id="zypper---opensuse"></a>
## zypper：openSUSE

zypper 从 `/etc/zypp/repos.d` 读取软件源，而不是旧 README 放置文件的 `/etc/yum.repos.d`：如果你按旧 README 操作过，zypper 从未使用过那个软件源。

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

zypper 会询问一次是否信任该密钥：请确认它显示的指纹与上面的一致。

<a id="apk---alpine"></a>
## apk：Alpine

Alpine 软件源将会下线：apk 只通过索引检查软件源，而 `tele` 软件源的托管服务不为索引签名。因此改为从签名的软件包文件安装 `tele`。从 `/etc/apk/repositories` 中删除包含 `alpine.fury.io/sorokin-vladimir` 的那一行，然后运行：

```sh
sudo curl -fsSL -o /etc/apk/keys/tele.rsa.pub \
  https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.rsa.pub
v=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/sorokin-vladimir/tele/releases/latest)
v=${v##*/v}
curl -fsSLO "https://github.com/sorokin-vladimir/tele/releases/download/v$v/tele_${v}_$(uname -m).apk"
sudo apk add "./tele_${v}_$(uname -m).apk"
```

如果文件的签名与密钥不符，apk 会拒绝安装。要升级，请再次运行最后四行。

<a id="when-tele-could-not-read-the-file"></a>
## tele 无法读取文件时

umask 为 `077` 时，旧 README 的命令会让软件源文件只有 root 能读，这时 `tele` 无法判断其中是否有旧的配置行。请自己查看：

```sh
sudo cat /etc/apt/sources.list.d/tele.list   # or the file tele named
```

如果其中有 `trusted=yes` 或 `gpgcheck=0`，请按上面的说明替换。如果其中已经是 `signed-by=` 或 `gpgcheck=1`，则无需任何操作。
