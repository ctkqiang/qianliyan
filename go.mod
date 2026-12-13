module github.com/ctkqiang/qianliyan

// 1.22 keeps `go install` usable on Termux and every distro Go that ships a
// recent toolchain. The code only relies on mature stdlib APIs (embed, maps,
// slices-free) so there is no reason to require a newer language version.
go 1.22
