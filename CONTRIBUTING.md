# Contributing

Broadcasters, streaming-server and player developers, and directory builders are welcome.

## How a change gets in
1. **Open an issue** describing the problem and the change you propose. Small fixes (typos, broken links, clearer wording) can go straight to a pull request.
2. **Send a pull request** that changes `SPECIFICATION.md`, the affected files in `schema/`, and the `examples/`. Every example must still validate against the schemas, and every new rule needs an example or a counter-example.
3. **Review.** A change to the data model or to a MUST rule stays open for comment for at least 30 days before it is merged. Editorial changes may be merged sooner.
4. **Versions.** While the version starts with `0.`, any release may change anything; each release lists its changes. After 1.0, a minor version only adds optional members, and anything else needs a new major version.

## Ground rules
- Keep it small. A rule that no publisher or consumer will implement does not belong here.
- Name only what exists. Do not reference libraries, services or domains as available before they are.
- Reuse existing standards (RFCs, Podcasting 2.0) instead of inventing parallel ones.

## Where to go
- Questions: [GitHub Discussions](https://github.com/Tend-Stack/radio2/discussions). See [SUPPORT.md](SUPPORT.md).
- Bugs, proposals and editorial fixes: open an issue with one of the [issue forms](https://github.com/Tend-Stack/radio2/issues/new/choose).
- Security problems: follow [SECURITY.md](SECURITY.md). Do not open a public issue.
- Conduct: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
- The [wiki](https://github.com/Tend-Stack/radio2/wiki) lists implementations and holds maintainer notes.

## Licence
By contributing you agree that your contribution is licensed under the MIT licence of this repository.
