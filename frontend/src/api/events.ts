/**
 * File: events.ts
 * Purpose: Thin wrapper around Wails v3 @wailsio/runtime Events API
 * Source: https://v3.wails.io/migration/v2-to-v3/
 */

import { Events } from '@wailsio/runtime'

/**
 * Subscribes to a backend event emitted via Wails v3 `app.Event.Emit`.
 * Unwraps `event.data` and returns the unsubscribe function.
 */
export function onBackendEvent<T = unknown>(
  eventName: string,
  handler: (payload: T) => void
): () => void {
  return Events.On(eventName, (event) => {
    handler(event.data as T)
  })
}
