// One toast at a time: an action either worked or it did not, and the user should
// not have to hunt for the reason.

export const toast = $state({ message: '', kind: 'success' })

let timer

export function notify(message, kind = 'success') {
  toast.message = message
  toast.kind = kind
  clearTimeout(timer)
  timer = setTimeout(() => {
    toast.message = ''
  }, 4200)
}

export function fail(error) {
  notify(error?.message || String(error), 'error')
}

export function clear() {
  toast.message = ''
}
