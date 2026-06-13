# modcacheclear
[![Documentation](https://img.shields.io/badge/docs-github.io-green)](https://solsw.github.io/modcacheclear/)

**modcacheclear** tool clears Go [module cache](https://go.dev/ref/mod#module-cache).

**modcacheclear** operates on modules from the [module cache](https://go.dev/ref/mod#module-cache) which have [go.mod](https://go.dev/ref/mod#go-mod-file) file and valid [SemVer](https://semver.org/#semantic-versioning-specification-semver) in the corresponding directory name.

**modcacheclear** without any flags prints [versions](https://go.dev/ref/mod#versions) of all modules (identified with [module paths](https://go.dev/ref/mod#module-path)) from the [module cache](https://go.dev/ref/mod#module-cache).

**modcacheclear** tool supports the following flags:

***-regex*** regular expression pattern to match [module path](https://go.dev/ref/mod#module-path)

`modcacheclear -regex ^github.com/solsw` prints [versions](https://go.dev/ref/mod#versions) of all modules starting with 'github.com/solsw' from the [module cache](https://go.dev/ref/mod#module-cache).

***-keep*** number of module [versions](https://go.dev/ref/mod#versions) to keep

`modcacheclear -regex github.com/solsw/modhelper -keep 2` removes all but two [versions](https://go.dev/ref/mod#versions) with [maximum](https://semver.org/#spec-item-11) [SemVer](https://semver.org/#semantic-versioning-specification-semver) of 'github.com/solsw/modhelper' module from the [module cache](https://go.dev/ref/mod#module-cache).

`modcacheclear -keep 1` removes all but one [version](https://go.dev/ref/mod#versions) with [maximum](https://semver.org/#spec-item-11) [SemVer](https://semver.org/#semantic-versioning-specification-semver) of all modules from the [module cache](https://go.dev/ref/mod#module-cache).

***-removeall*** remove all module [versions](https://go.dev/ref/mod#versions)

`modcacheclear -regex github.com/solsw/modhelper -removeall` removes all [versions](https://go.dev/ref/mod#versions) of 'github.com/solsw/modhelper' module from the [module cache](https://go.dev/ref/mod#module-cache); if then the parent directory becomes empty, it is also deleted.

Since ***-removeall*** without ***-regex*** would remove the entire [module cache](https://go.dev/ref/mod#module-cache), it is rejected (unless ***-dryrun*** is also specified) - use `go clean -modcache` instead. ***-removeall*** and ***-keep*** are mutually exclusive.

***-dryrun*** only print what would be deleted, without deleting anything

`modcacheclear -regex github.com/solsw/modhelper -removeall -dryrun` prints all [versions](https://go.dev/ref/mod#versions) of 'github.com/solsw/modhelper' module that would be deleted by ***-removeall***, without deleting them.

***-printskipped*** print skipped [module paths](https://go.dev/ref/mod#module-path)

***-nooutput*** produce no output except errors

Since ***-nooutput*** suppresses the output that ***-dryrun*** and ***-printskipped*** exist to produce, ***-nooutput*** is mutually exclusive with each of them.
