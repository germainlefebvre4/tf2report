# Vendor icons

The icons in `aws/`, `azure/` and `gcp/` are a selection of the official architecture icons of
Amazon Web Services, Microsoft Azure and Google Cloud. They remain the property of their owners
and are used under the terms published with each icon set:

- AWS: https://aws.amazon.com/architecture/icons/
- Azure: https://learn.microsoft.com/azure/architecture/icons/
- Google Cloud: https://cloud.google.com/icons
- Kubernetes: https://github.com/kubernetes/community/tree/main/icons (The Kubernetes Icons Set, licensed under
  a choice of Apache-2.0 or CC-BY-4.0, copyright The Kubernetes Authors; used here under CC-BY-4.0 with
  this attribution; the files were simplified: editor metadata removed, numbers rounded to 3 decimals)

The isometric style (`--style isometric`) draws its slabs and blocks with plain SVG shapes written by
tf2report; no third-party artwork is used for them and the icons above are placed on the blocks unchanged.

They are generated, not edited by hand: run `scripts/build-icons.py` on the downloaded packs.
The original generic glyphs of tf2report live in `../` and are unrelated to these files.
