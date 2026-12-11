# Switching to signed packages

`tele`'s Linux packages are signed, and its repositories are now set up so that the package manager checks them.
A repository added by the README before 2.1.7 tells the package manager to take whatever the repository serves, with no check at all.
Such a line will stop working in a later release, when the old repositories are taken down.

`tele` 2.1.7 looks for such a line at start and, if it finds one, says once which file holds it.
Replace it as below for your package manager.

## The signing key

Packages and repositories are signed with this key:

```text
746A 3203 DFCA 9ADC 057D  9AE6 B602 55C5 7AA7 34BA
tele release signing
```

It lives in the repository as [`keys/tele.asc`](../keys/tele.asc).
The Alpine package is signed with an RSA key of its own, [`keys/tele.rsa.pub`](../keys/tele.rsa.pub).

## apt - Debian, Ubuntu, Mint

```sh
sudo install -d -m 755 /etc/apt/keyrings
curl -fsSL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc \
  | sudo tee /etc/apt/keyrings/tele.asc > /dev/null
echo 'deb [signed-by=/etc/apt/keyrings/tele.asc] https://apt.fury.io/sorokin-vladimir/ * *' \
  | sudo tee /etc/apt/sources.list.d/tele.list > /dev/null
sudo chmod 644 /etc/apt/keyrings/tele.asc /etc/apt/sources.list.d/tele.list
sudo apt update
```

This writes over `/etc/apt/sources.list.d/tele.list`.
If `tele` named another file, such as `/etc/apt/sources.list` or a `.sources` file left by `apt modernize-sources`, delete the old entry for `apt.fury.io/sorokin-vladimir` from it: apt refuses to run with two entries for one repository signed by different keys.

## dnf - Fedora, RHEL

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

dnf asks once whether to import the key: check that the fingerprint it shows is the one above.

## zypper - openSUSE

zypper reads its repositories from `/etc/zypp/repos.d`, not from `/etc/yum.repos.d`, where the old README put the file: if you followed it, zypper never used that repository.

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

zypper asks once whether to trust the key: check that the fingerprint it shows is the one above.

## apk - Alpine

The Alpine repository goes away: apk checks a repository only by its index, and the host of `tele`'s repositories does not sign one.
`tele` is installed as a signed package file instead.
Delete the line with `alpine.fury.io/sorokin-vladimir` from `/etc/apk/repositories`, then:

```sh
sudo curl -fsSL -o /etc/apk/keys/tele.rsa.pub \
  https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.rsa.pub
v=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/sorokin-vladimir/tele/releases/latest)
v=${v##*/v}
curl -fsSLO "https://github.com/sorokin-vladimir/tele/releases/download/v$v/tele_${v}_$(uname -m).apk"
sudo apk add "./tele_${v}_$(uname -m).apk"
```

apk refuses the file if its signature does not match the key.
To upgrade, run the last four lines again.

## When tele could not read the file

With a umask of `077`, the old README's commands left the repository file readable by root alone, and then `tele` cannot tell whether it holds the old line.
Look yourself:

```sh
sudo cat /etc/apt/sources.list.d/tele.list   # or the file tele named
```

If it has `trusted=yes`, or `gpgcheck=0`, replace it as above.
If it already has `signed-by=` or `gpgcheck=1`, there is nothing to do.
