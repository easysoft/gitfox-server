# Third-Party Notices

This file records third-party source code used or adapted by GitFox Community.
It must be distributed together with `LICENSE`, `NOTICE`, and the applicable
license texts under `LICENSES/`.

## Harness

- Source: https://github.com/harness/harness.git
- Version/Commit: `08899ac7793ad97cd8f549dcd2cc5dd0edf7d57d`
- License: Apache License 2.0
- GitFox Community contains Apache-2.0-derived Harness code in shared
  infrastructure such as `pkg/git`, `pkg/livelog`, `pkg/stream`, and `pkg/ssh`.
- The paid Maven implementation is distributed from GitFox Pro and carries its
  own Apache attribution in the Pro repository.

Original NOTICE from Harness:

```text
Copyright 2024 Harness, Inc.

This product includes software developed at

https://github.com/goharbor/harbor
Licensed under the Apache License, Version 2.0

https://github.com/distribution/distribution
Licensed under the Apache License, Version 2.0

https://gitlab.com/gitlab-org/container-registry
Licensed under the Apache License, Version 2.0
```

## Docker, Inc.

- Source: https://github.com/docker/docker.git
- Version: `v24.0.7+incompatible`
- License: Apache License 2.0
- GitFox modified source:
  - `pkg/runner/docker/internal/docker/stdcopy/`

Original NOTICE from Docker:

```text
Docker
Copyright 2012-2017 Docker, Inc.

This product includes software developed at Docker, Inc. (https://www.docker.com).

This product contains software (https://github.com/creack/pty) developed
by Keith Rarick, licensed under the MIT License.

The following is courtesy of our legal counsel:


Use and transfer of Docker may be subject to certain restrictions by the
United States and other governments.
It is your responsibility to ensure that your use and/or transfer does not
violate applicable laws.

For more information, please see https://www.bis.doc.gov

See also https://www.apache.org/dev/crypto.html and/or seek legal counsel.
```

## Drone.IO, Inc.

- Sources:
  - https://github.com/drone/runner-go.git
  - https://github.com/drone/drone-go.git
- Versions:
  - `github.com/drone/runner-go v1.12.6` via the internal fork configured in
    `go.mod`
  - `github.com/drone/drone-go v1.7.1`
- License: PolyForm Shield License 1.0.0, as retained in the derived source
  headers and the upstream `runner-go` license.
- GitFox modified source:
  - `pkg/runner/docker/engine2/`
  - `pkg/pipeline/spec/parse/`
  - Other files retaining a Drone.IO copyright header

Original NOTICE from Drone:

```text
Drone
Copyright 2019 Drone.IO, Inc

This product includes software developed at Drone.IO, Inc.
(http://drone.io/).
```

The Apache License 2.0 full text is available at
[LICENSES/Apache-2.0.txt](LICENSES/Apache-2.0.txt).
The PolyForm Shield License 1.0.0 text is available at
[LICENSES/PolyForm-Shield-1.0.0.md](LICENSES/PolyForm-Shield-1.0.0.md).

Harness names, logos, and trademarks remain the property of their respective
owners. Their use here identifies source provenance only and does not imply
sponsorship, endorsement, or certification by Harness, Inc.

Docker and Drone.IO names, logos, and trademarks remain the property of their
respective owners. Their use here identifies source provenance only and does
not imply sponsorship, endorsement, or certification.
