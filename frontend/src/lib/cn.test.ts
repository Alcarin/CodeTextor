import { describe, expect, it } from 'vitest';
import { cn } from './cn';

describe('cn', () => {
  it('merges conditional class names', () => {
    expect(cn('px-2', false && 'hidden', 'py-1')).toBe('px-2 py-1');
  });

  it('resolves conflicting Tailwind utility classes in favor of the last one', () => {
    expect(cn('px-2 py-1 bg-surface-panel', 'px-4 bg-accent')).toBe(
      'py-1 px-4 bg-accent'
    );
  });
});
