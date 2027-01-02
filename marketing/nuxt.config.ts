// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  nitro: {
    preset: 'cloudflare_module'
  },
  css: ['~/assets/css/main.css'],
  app: {
    head: {
      title: 'Hyas — Database schemas as code',
      meta: [
        { name: 'description', content: 'Database schemas as code — inspect, diff, apply. Declarative PostgreSQL migrations configured with Starlark.' },
        { name: 'theme-color', content: '#73C3E2' }
      ],
      link: [
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
        {
          rel: 'stylesheet',
          href: 'https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;600;700&family=PT+Serif:wght@400;700&family=Space+Grotesk:wght@500;700&display=swap'
        }
      ]
    }
  }
})
