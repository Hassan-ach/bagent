# pstack

Vendored from <https://github.com/ahmedbenaw/pstack> at `d478a0dd244b72c5bbac8c98b132c373a3502375` for the `pstack` profile.

Resources are canonical bagent resources: upstream content is copied under
`frameworks/pstack/`, with the upstream YAML frontmatter moved into each
`manifest.yaml` and provenance recorded in `source.yaml`.

Harness-specific assets (MCP configs, hook scripts, plugin manifests) are stored
as `automation` resources so bagent renders them into each harness's native shape.
See the profile with `bagent profile show pstack`.

Upstream license: see LICENSE in this directory.
