import { defineConfig } from "vitepress";

export default defineConfig({
	title: "Sentinel",
	description:
		"System-level website blocker with timers, schedules, profiles, and intentional friction for unblocking.",
	locales: {
		root: { label: "English", lang: "en-US", dir: "ltr" },
	},
	themeConfig: {
		logo: "/logo.svg",
		nav: [
			{ text: "Documentation", link: "/docs/introduction" },
			{ text: "CLI Reference", link: "/docs/reference/cli" },
			{ text: "API Reference", link: "/docs/reference/cli" },
		],
		sidebar: {
			"/": [],
			"/docs/": [
				{
					text: "Getting started",
					items: [
						{ text: "Introduction", link: "/docs/introduction" },
						{ text: "Installation", link: "/docs/installation" },
					],
				},
				{
					text: "Core concepts",
					items: [
						{ text: "How Sentinel works", link: "/docs/core-concepts" },
						{ text: "Blocklists", link: "/docs/blocklists" },
						{ text: "Challenges", link: "/docs/challenges" },
						{ text: "Configuration", link: "/docs/configuration" },
						{ text: "Profiles", link: "/docs/profiles" },
						{ text: "Scheduling", link: "/docs/scheduling" },
					],
				},
				{
					text: "Advanced topics",
					items: [
						{ text: "Firewall layer", link: "/docs/advanced/firewall-layer" },
						{
							text: "systemd service",
							link: "/docs/advanced/systemd-service",
						},
						{
							text: "Custom blocklists",
							link: "/docs/advanced/custom-blocklists",
						},
						{
							text: "GUI guidelines",
							link: "/docs/advanced/gui-guidelines",
						},
					],
				},
				{
					text: "Reference",
					items: [{ text: "CLI", link: "/docs/reference/cli" }],
				},
			],
			"/reference/": [
				{
					text: "Reference",
					items: [
						{ text: "CLI Reference", link: "/docs/reference/cli" },
						{ text: "Go Reference", link: "https://pkg.go.dev/github.com/ju4n97/sentinel" },
					],
				},
			],
		},
		socialLinks: [{ icon: "github", link: "https://github.com/ju4n97/sentinel" }],
		footer: {
			message: "Released under the MIT License.",
			copyright: "Copyright © 2025-present Juan",
		},
		search: {
			provider: "local",
		},
	},
});
