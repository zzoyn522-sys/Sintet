# Sintet project preferences

- Publish launcher fixes and features to the TEST channel after verification unless the user asks to skip publication. Follow the release audience explicitly requested by the user.
- Use en dashes (U+2013) for punctuation dashes in user-facing text and replies; do not use U+2014.
- Account-scoped test releases must display `Sintet <base version> TEST` in the launcher and updater. Keep a separate numeric build version for upgrade ordering; build with `main.launcherChannel=test` and sign the manifest with `-channel test`.
- A targeted rollout must not change the public `launcher/stable/latest.json` manifest. Resolve its recipient by permanent Sintet ID, not by a caller-supplied nickname.
- Starting with stable 0.9.10, deliver account-scoped updates through the authenticated release service and the normal updater, without asking users to transfer files. Use the website repository's `scripts/publish-launcher-rollout.mjs` with `--test`, `--recipient`, and a rollout guard. Pass `--stable` only when a public release is explicitly authorized.
