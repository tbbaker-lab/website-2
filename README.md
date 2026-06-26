# Vortex Showcase

A polished, responsive landing page for the Vortex educational security-tool interface.

> **Responsible-use notice:** This project is a visual showcase only. It does not run scanning, exploitation, credential, denial-of-service, or remote-access features. Use real security tooling only on systems you own or have explicit written authorization to test.

## Included

- Responsive cyber-terminal design
- Original screenshots supplied for the project
- Discord invite: `https://discord.gg/PwpavmY6Kv`
- Screenshot lightbox, animated terminal, subtle network background
- Accessibility and reduced-motion support
- Offline cache / installable web manifest
- Metadata, favicon, robots file, and sitemap starter
- Windows `.exe` launcher that serves the static site only on `127.0.0.1`

## Publish on GitHub Pages

1. Create a new GitHub repository.
2. Upload **the contents of the `site` folder** to the repository root.
3. Open **Settings → Pages**.
4. Under **Build and deployment**, choose **Deploy from a branch**.
5. Select the `main` branch and `/ (root)`, then save.
6. Replace the placeholder URL in `sitemap.xml` with your published GitHub Pages URL.

No build step or framework is required.

## Run locally without the EXE

Open `site/index.html` directly, or use any small local HTTP server. The service worker works only when served over HTTP/HTTPS.

To rebuild the Windows launcher with Go installed:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o VortexShowcase.exe launcher.go
```

## Windows launcher

Double-click `VortexShowcase.exe`. It starts a local-only server and opens the site in your default browser. Closing the console window stops it.

The launcher binds to `127.0.0.1`, so it is not exposed to other devices on your network.

## Customize

- Main page: `site/index.html`
- Design: `site/styles.css`
- Interactions: `site/script.js`
- Screenshots: `site/assets/screenshots/`
- Discord invite: search for `discord.gg/PwpavmY6Kv` in `site/index.html`

## License

Website template code is provided under the MIT License. Screenshots, project name, branding, and third-party content remain the property of their respective owners.
