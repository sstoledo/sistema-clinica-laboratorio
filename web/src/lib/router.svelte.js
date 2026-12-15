// Hash-based routing. A course project does not need a router dependency, and a
// hash route survives a page reload without any server-side rewrite rule.

function parse(hash) {
  const raw = (hash || '').replace(/^#/, '') || '/panel'
  const path = raw.split('?')[0]
  return { path, parts: path.split('/').filter(Boolean) }
}

export const route = $state(parse(''))

export function startRouter() {
  const sync = () => {
    const next = parse(window.location.hash)
    route.path = next.path
    route.parts = next.parts
  }
  window.addEventListener('hashchange', sync)
  sync()
}

export function navigate(path) {
  if (window.location.hash === `#${path}`) {
    route.path = path
    route.parts = path.split('/').filter(Boolean)
    return
  }
  window.location.hash = path
}
