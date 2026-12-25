// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// Deployed as a GitHub Pages project site (https://manuelzzz.github.io/versiongate),
// not a custom domain — see specs/decisions/docs-site.md.
export default defineConfig({
	site: 'https://manuelzzz.github.io',
	base: '/versiongate',
	integrations: [
		starlight({
			title: 'VersionGate',
			logo: {
				src: './src/assets/logo.svg',
				alt: 'VersionGate',
			},
			description:
				'A self-hosted, API-first service for managing mobile application releases and evaluating update policies.',
			social: [
				{ icon: 'github', label: 'GitHub', href: 'https://github.com/manuelzzz/versiongate' },
			],
			editLink: {
				baseUrl: 'https://github.com/manuelzzz/versiongate/edit/main/docs/',
			},
			customCss: ['./src/styles/theme.css'],
			components: {
				Footer: './src/components/Footer.astro',
			},
			sidebar: [
				{ label: 'Installation', slug: 'installation' },
				{ label: 'Reverse proxy (TLS & rate limiting)', slug: 'reverse-proxy' },
				{
					label: 'CLI',
					items: [
						{ label: 'Bootstrap', slug: 'bootstrap' },
						{ label: 'Managing the database schema', slug: 'migrations' },
					],
				},
				{
					label: 'API',
					items: [
						{ label: 'Publishing Releases', slug: 'publishing-releases' },
						{ label: 'Update Check', slug: 'update-check' },
						{ label: 'OpenAPI Reference', link: '/api-reference/' },
						{ label: 'Swagger UI', link: '/swagger/' },
					],
				},
				{ label: 'Contribute', slug: 'contribute' },
			],
		}),
	],
});
