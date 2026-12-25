import { describe, it, expect, vi, beforeEach } from 'vitest'

const { mockOn } = vi.hoisted(() => ({
  mockOn: vi.fn(),
}))

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: mockOn,
  },
}))

import { onBackendEvent } from './events'

describe('onBackendEvent', () => {
  beforeEach(() => {
    mockOn.mockReset()
  })

  it('unwraps event.data from Wails v3 WailsEvent and returns unsubscribe handle', () => {
    const unsubscribe = vi.fn()
    let registeredCallback: ((ev: { name: string; data: unknown }) => void) | undefined

    mockOn.mockImplementation((_name, cb) => {
      registeredCallback = cb
      return unsubscribe
    })

    const received: Array<{ status: string }> = []
    const off = onBackendEvent<{ status: string }>('mcp:status', (payload) => {
      received.push(payload)
    })

    expect(mockOn).toHaveBeenCalledWith('mcp:status', expect.any(Function))
    registeredCallback?.({ name: 'mcp:status', data: { status: 'running' } })
    expect(received).toEqual([{ status: 'running' }])

    off()
    expect(unsubscribe).toHaveBeenCalledTimes(1)
  })
})
