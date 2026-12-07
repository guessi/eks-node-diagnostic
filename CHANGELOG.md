<!-- markdownlint-disable -->

# v1.15.0 / 2026-12-07

* Bump Kubernetes SDK v0.36.7
* Built with go1.27.4
* Bump actions/stale@v11
* Support "categories" for NodeDiagnostic log capture
* Support waiting for NodeDiagnostic log capture result
* Support resource-based hostname passing
* Support China/GovCloud regions hostname passing
* Apply NodeDiagnostic objects with structured types
* Fix "region" not being loaded issue

# v1.14.0 / 2026-10-22

* Built with go1.27.3
* Bump dependencies

# v1.13.0 / 2026-10-05

* Bump Kubernetes SDK v0.36.5
* Built with go1.26.8
* Bump dependencies

# v1.12.1 / 2026-07-28

* Fix missing `--version`/`-v` support

# v1.12.0 / 2026-07-26

* Bump Kubernetes SDK v0.36.3
* Built with go1.26.5
* Bump dependencies

 # v1.11.0 / 2026-06-09

* Bump Kubernetes SDK v0.36.1
* Built with go1.26.4
* Bump dependencies

# v1.10.0 / 2026-05-14

* Bump Kubernetes SDK v0.35.5
* Built with go1.25.10
* Bump dependencies

# v1.9.2 / 2026-03-20

* Handle NodeDiagnostic already exists error with clear message

# v1.9.1 / 2026-03-19

* Validate NodeDiagnostic CRD existence before applying resources
* Fix misleading comment for the `region` parameter passing
* Built with go1.25.8

# v1.9.0 / 2026-03-18

* Support "node" destination type for NodeDiagnostic
* Allow IP-based hostname for node name
* Bump Kubernetes SDK v0.35.2
* Miscellaneous improvements

# v1.8.0 / 2026-02-07

* Bump dependencies
* Release new version to address new CVE - https://pkg.go.dev/vuln/GO-2026-4433

# v1.7.0 / 2026-01-01

* Built with Kubernetes SDK v0.35.0
* Bump dependencies

# v1.6.0 / 2025-11-29

* Add configurable timeout for operations (default: 30s)
* Add default value for expiredSeconds when not specified (default: 300s)
* Miscellaneous improvements
* Built with Kubernetes SDK v0.34.2
* Bump dependencies

# v1.5.0 / 2025-09-10

* Built with go1.25
* Built with Kubernetes SDK v0.34.0
* Bump dependencies

# v1.4.3 / 2025-08-18

* Bump dependencies

# v1.4.2 / 2025-07-02

* Bump dependencies

# v1.4.1 / 2025-06-28

* Bump dependencies

# v1.4.0 / 2025-05-22

* Migrate to github.com/urfave/cli/v3
* Bump dependencies

# v1.3.0 / 2025-04-04

* Build with go1.24.2
* Bump dependencies

# v1.2.0 / 2025-02-11

* Remove flags support
* Apply `NodeDiagnostic` objects with Kubernetes SDK natively

# v1.1.2 / 2025-02-05

* Support batch `NodeDiagnostic` objects apply

# v1.0.0 / 2025-01-23

* Initial Release
