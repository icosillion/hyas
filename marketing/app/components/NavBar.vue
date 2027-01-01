<template>
  <header class="nav-wrap">
    <div class="container nav-inner">
      <div class="brand-group">
        <NuxtLink to="/" class="brand">
          <span class="brand-mark" aria-hidden="true">
            <span class="px" />
            <span class="px px-light" />
            <span class="px px-light" />
            <span class="px" />
          </span>
          <span class="brand-text">HYAS</span>
          <span class="brand-tag">v1</span>
        </NuxtLink>
        <a
          href="https://bundlelab.co"
          target="_blank"
          rel="noopener noreferrer"
          class="brand-by"
        >
          by BundleLab
        </a>
      </div>

      <nav class="nav-links" aria-label="Primary">
        <NuxtLink to="/#preview">Live Diff</NuxtLink>
        <NuxtLink to="/#workflow">Workflow</NuxtLink>
        <NuxtLink to="/#features">Features</NuxtLink>
        <NuxtLink to="/#quickstart">Quickstart</NuxtLink>
        <NuxtLink to="/docs">Docs</NuxtLink>
      </nav>

      <div class="nav-actions">
        <a
          href="https://github.com/icosillion/hyas"
          target="_blank"
          rel="noopener noreferrer"
          class="pop-btn pop-btn-white nav-gh"
        >
          GitHub ↗
        </a>
      </div>
    </div>
  </header>
</template>

<style scoped>
.nav-wrap {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--hyas-white);
  border-bottom: var(--border-ink);
}

.nav-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  height: 70px;
}

.brand-group {
  display: inline-flex;
  align-items: center;
  gap: 0.6rem;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.6rem;
  text-decoration: none;
  color: var(--hyas-navy);
}

.brand-by {
  font-family: var(--font-mono);
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--hyas-navy);
  text-decoration: none;
  padding: 0.12rem 0.32rem;
  border-bottom: 2px solid var(--hyas-sky);
  transition: background-color 0.12s ease;
}

.brand-by:hover {
  background: var(--hyas-sky);
}

.brand-mark {
  display: grid;
  grid-template-columns: repeat(2, 10px);
  grid-template-rows: repeat(2, 10px);
  border: 2px solid var(--hyas-navy);
  box-shadow: 3px 3px 0 var(--hyas-navy);
}

.px {
  background: var(--hyas-navy);
}

.px-light {
  background: var(--hyas-sky);
}

.brand-text {
  font-family: var(--font-display);
  font-weight: 800;
  font-size: 1.4rem;
  letter-spacing: -0.02em;
}

.brand-tag {
  font-family: var(--font-mono);
  font-size: 0.7rem;
  font-weight: 700;
  background: var(--hyas-sky);
  border: 2px solid var(--hyas-navy);
  padding: 0.1rem 0.38rem;
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 1.5rem;
}

.nav-links a {
  font-weight: 700;
  font-size: 0.92rem;
  text-decoration: none;
  color: var(--hyas-navy);
  padding: 0.25rem 0.4rem;
  border-bottom: 2px solid transparent;
  transition: border-color 0.12s ease, background-color 0.12s ease;
}

.nav-links a:hover {
  background: var(--hyas-ice);
  border-bottom-color: var(--hyas-navy);
}

.nav-gh {
  padding: 0.48rem 0.95rem;
  font-size: 0.85rem;
}

@media (max-width: 768px) {
  .nav-links {
    display: none;
  }
}

@media (max-width: 480px) {
  .brand-by {
    display: none;
  }
}
</style>
