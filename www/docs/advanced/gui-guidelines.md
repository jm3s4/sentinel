# GUI guidelines

Sentinel exposes a lightweight REST API using JSON over HTTP. Any GUI capable of making HTTP requests can interact with it.

## Why a REST API?

Spawning the CLI on every interaction has drawbacks: output parsing is brittle, concurrent GUI events can lead to race conditions, and repeated subprocess creation adds unnecessary latency. A REST API avoids these issues and allows a GUI to remain responsive and stateful while Sentinel runs in the background.

## Native and cross-platform GUI options

Native interfaces can be built using platform toolkits:

- Linux: GTK or Qt
- macOS: AppKit or SwiftUI
- Windows: WinUI or WPF

For cross-platform UIs with a single codebase, there are several options: Wails, Tauri, Electron, or a web-based interface using Bun or Node.js, with or without containerization.

## Minimal web-based example

This example uses a static HTML file served with Bun and the browser `fetch` API. It demonstrates how a lightweight web UI can communicate with Sentinel running locally through its REST API. The goal is not to build a full application, but to show how a GUI can query state and trigger actions without spawning `sentinel` as a subprocess on every interaction.

<!-- TODO: Add demo -->
