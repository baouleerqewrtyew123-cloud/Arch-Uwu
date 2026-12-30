# Maintainer: arch-uwu contributors
pkgname=arch-uwu
pkgver=0.6.0
pkgrel=1
pkgdesc='TUI that turns an installed Arch Linux into a Catppuccin Mocha Lavender rice'
arch=('x86_64' 'aarch64')
url='https://example.invalid/arch-uwu' # TODO: set the real project URL
license=('GPL-3.0-or-later')
makedepends=('go')
optdepends=('sudo: only needed to set the SDDM login theme')
source=("$pkgname-$pkgver.tar.gz")
sha256sums=('SKIP') # TODO: real checksum once a release tarball exists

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
  install -Dm755 install.sh "$pkgdir/usr/share/arch-uwu/install.sh"
  install -Dm644 configs/fastfetch/config.jsonc "$pkgdir/usr/share/arch-uwu/configs/fastfetch/config.jsonc"
  install -Dm644 configs/fish/fastfetch.fish "$pkgdir/usr/share/arch-uwu/configs/fish/fastfetch.fish"
  install -Dm644 configs/wofi/config "$pkgdir/usr/share/arch-uwu/configs/wofi/config"
  install -Dm644 configs/wofi/style.css "$pkgdir/usr/share/arch-uwu/configs/wofi/style.css"
  install -Dm644 LICENSE "$pkgdir/usr/share/licenses/$pkgname/LICENSE"
  install -Dm644 README.md "$pkgdir/usr/share/doc/$pkgname/README.md"
}
