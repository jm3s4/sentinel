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
			{ text: "Guide", link: "/docs/introduction" },
			{ text: "Reference", link: "/reference/cli" },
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
						{ text: "Unblock challenges", link: "/docs/unblock-challenges" },
						{ text: "Configuration", link: "/docs/configuration" },
						{ text: "Profiles", link: "/docs/profiles" },
						{ text: "Scheduling", link: "/docs/scheduling" },
					],
				},
				{
					text: "Advanced topics",
					items: [
						{ text: "Firewall Layer", link: "/docs/advanced/firewall-layer" },
						{
							text: "systemd service",
							link: "/docs/advanced/systemd-service",
						},
						{
							text: "Custom blocklists",
							link: "/docs/advanced/custom-blocklists",
						},
					],
				},
				{
					text: "Misc",
					items: [{ text: "Comparison", link: "/docs/misc/comparison" }],
				},
			],
			"/reference/": [
				{
					text: "Reference",
					items: [
						{ text: "CLI Commands", link: "/docs/reference/cli" },
						{ text: "Configuration File", link: "/docs/reference/config-file" },
						{ text: "Go Reference", link: "/docs/reference/api" },
					],
				},
			],
		},
		socialLinks: [{ icon: "codeberg", link: "https://github.com/ju4n97/sentinel" }],
		footer: {
			message: "Released under the MIT License.",
			copyright: "Copyright © 2025-present Juan",
		},
		search: {
			provider: "local",
		},
	},
});
