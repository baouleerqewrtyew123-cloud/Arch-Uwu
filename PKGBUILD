# Maintainer: arch-uwu contributors
pkgname=arch-uwu
pkgver=0.8.0
pkgrel=1
pkgdesc='TUI that applies the user PinkDark configs on an existing Arch Linux'
arch=('x86_64' 'aarch64')
url='https://github.com/baouleerqewrtyew123-cloud/Arch-Uwu'
license=('GPL-3.0-or-later')
makedepends=('go')
source=("$pkgname-$pkgver.tar.gz")
sha256sums=('SKIP')

build() {
  cd "$pkgname"
  export CGO_ENABLED=0 GOFLAGS="-trimpath -mod=readonly"
  go build -o arch-uwu ./cmd/arch-uwu
}

check() {
  cd "$pkgname"
  go test ./...
}

package() {
  cd "$pkgname"
  install -Dm755 arch-uwu "$pkgdir/usr/bin/arch-uwu"
  install -Dm644 LICENSE "$pkgdir/usr/share/licenses/$pkgname/LICENSE"
  install -Dm644 README.md "$pkgdir/usr/share/doc/$pkgname/README.md"
  install -Dm644 README.ru.md "$pkgdir/usr/share/doc/$pkgname/README.ru.md"
}
