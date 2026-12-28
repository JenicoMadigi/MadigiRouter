# MAR / AstrLink Licensing

> **MAR modification statement/Modification notice**: MAR (Madigi Router - AstrLink) is a modified version created by Madigi based on AstrLink 0.3.20 (`e617773`). The modifications include brand name, theme color palette, logo, icon and tray assets, installer brand, product documentation and release automation. The original privacy protection, upstream access, routing and protocol conversion functional modules are not changed. This warehouse is the source code release location for the corresponding version of MAR (<https://github.com/JenicoMadigi/MadigiRouter>). The instructions below regarding AstrLink's own source code, RelayKit and distribution obligations also apply to MAR and its downstream partners. The original upstream source code is located at <https://github.com/Calcium-Ion/AstrLink>.

## Licensing terms

### First-party source and RelayKit

AstrLink's own source code is licensed under the Apache License 2.0 in the root
[LICENSE](LICENSE), which retains the standard license text. Third-party
components retain their own licenses, copyright notices and attributions.

Core directly links
[RelayKit](https://github.com/QuantumNous/new-api/tree/main/relaykit), which is
licensed under the [GNU Affero General Public License v3.0][agpl]. This project
grants no alternative Apache-2.0 license for RelayKit, linking exception, or
exemption for AstrLink or its downstream recipients.

Core with RelayKit is a combined program. When conveyed, that combined program
must be licensed as a whole under AGPL-3.0, with the applicable copyright,
license and attribution notices preserved. The separate Apache-2.0 grant for
AstrLink's own source remains available, but does not permit conveying the
RelayKit-containing combination solely under Apache-2.0 or limiting source
obligations to the RelayKit library alone.

### Distribution, modification and network services

- When conveying a combined program containing RelayKit, comply with the
  applicable provisions of AGPL-3.0 sections 4, 5 and 6, including notices,
  modification statements and complete Corresponding Source with the relevant
  materials needed to build, install and run the work. The license defines the
  precise scope and permitted delivery methods.
- Under section 13, a modified covered program supporting remote network
  interaction must prominently offer all remote users free access to the
  complete Corresponding Source of that version. Linking RelayKit into your own
  program also requires considering the resulting combined work; leaving the
  library's source unchanged does not by itself exclude these obligations.
- AGPL-3.0 permits commercial use. Merely running an unmodified program, or
  communicating with it through an API as an independent program, does not by
  itself require adopting AGPL. Whether programs form a combined work depends on
  their actual relationship.

These rules also apply to downstream modifications and redistribution. The full
license texts govern; this explanation adds neither restrictions nor exceptions.

### Source locations

AstrLink source is available at <https://github.com/Calcium-Ion/AstrLink>.
RelayKit source is available at
<https://github.com/QuantumNous/new-api/tree/main/relaykit>; `core/go.mod` and
`core/go.sum` identify the dependency version used.

Distributors and service operators must provide Corresponding Source matching
the version actually delivered or running, including their modifications and
necessary build materials. A link to a repository's default branch alone does
not replace these obligations. Provide clear source access alongside downloads
or at the network interaction entry point as required by the applicable terms.

[agpl]: LICENSES/AGPL-3.0.txt
