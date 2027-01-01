<template>
  <footer class="footer-wrap">
    <div class="container footer-inner">
      <div class="footer-left">
        <span class="footer-logo">HYAS</span>
        <a
          href="https://bundlelab.co"
          target="_blank"
          rel="noopener noreferrer"
          class="footer-by"
        >
          by BundleLab
        </a>
        <span class="footer-tagline">Database schemas as code — inspect, diff, apply.</span>
      </div>

      <div class="footer-links">
        <NuxtLink to="/docs">Docs</NuxtLink>
        <NuxtLink to="/docs/github-actions">GitHub Actions</NuxtLink>
        <a href="https://github.com/icosillion/hyas" target="_blank" rel="noopener noreferrer">GitHub</a>
        <a href="https://github.com/icosillion/hyas/releases" target="_blank" rel="noopener noreferrer">Releases</a>
        <a href="https://github.com/bazelbuild/starlark" target="_blank" rel="noopener noreferrer">Starlark</a>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.footer-wrap {
  background: var(--hyas-white);
  border-top: var(--border-ink);
  padding: 2rem 0;
}

.footer-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.footer-left {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.85rem;
}

.footer-logo {
  font-family: var(--font-display);
  font-weight: 800;
  font-size: 1.2rem;
  background: var(--hyas-sky);
  border: 2px solid var(--hyas-navy);
  padding: 0.2rem 0.55rem;
  box-shadow: 3px 3px 0 var(--hyas-navy);
}

.footer-tagline {
  font-family: var(--font-mono);
  font-size: 0.82rem;
  font-weight: 600;
}

.footer-by {
  font-family: var(--font-mono);
  font-size: 0.82rem;
  font-weight: 700;
  color: var(--hyas-navy);
  text-decoration: none;
  border-bottom: 2px solid var(--hyas-sky);
  padding: 0.05rem 0.25rem;
  transition: background-color 0.12s ease;
}

.footer-by:hover {
  background: var(--hyas-sky);
}

.footer-links {
  display: flex;
  gap: 1.25rem;
}

.footer-links a {
  font-weight: 700;
  font-size: 0.9rem;
  color: var(--hyas-navy);
  text-decoration: none;
  border-bottom: 2px solid var(--hyas-sky);
}

.footer-links a:hover {
  background: var(--hyas-sky);
}
</style>
