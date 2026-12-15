import type { Directive } from 'vue'

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

type FocusTrapElement = HTMLElement & { __focusTrapCleanup?: () => void }

function visibleFocusables(el: HTMLElement): HTMLElement[] {
  return Array.from(el.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
    (node) => node.offsetParent !== null || node === document.activeElement,
  )
}

export const focusTrap: Directive<FocusTrapElement> = {
  mounted(el) {
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null

    const onKeydown = (event: KeyboardEvent) => {
      if (event.key !== 'Tab') return
      const items = visibleFocusables(el)
      if (items.length === 0) return
      const first = items[0]!
      const last = items[items.length - 1]!
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault()
        first.focus()
      }
    }

    el.addEventListener('keydown', onKeydown)
    window.requestAnimationFrame(() => {
      visibleFocusables(el)[0]?.focus()
    })

    el.__focusTrapCleanup = () => {
      el.removeEventListener('keydown', onKeydown)
      previous?.focus()
    }
  },
  unmounted(el) {
    el.__focusTrapCleanup?.()
  },
}
