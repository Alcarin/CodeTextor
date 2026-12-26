/**
 * Shared display formatting utilities for dates and byte sizes.
 */

export function formatRelativeDate(date?: Date | number | string): string {
  if (!date) return 'Never';

  const timestamp = typeof date === 'number' ? date * 1000 : date;
  const target = new Date(timestamp);
  if (Number.isNaN(target.getTime())) return 'Invalid date';

  const diffMs = Date.now() - target.getTime();
  const diffMins = Math.floor(diffMs / 60_000);
  const diffHours = Math.floor(diffMs / 3_600_000);
  const diffDays = Math.floor(diffMs / 86_400_000);

  if (diffMins < 1) return 'just now';
  if (diffMins < 60) return `${diffMins}m ago`;
  if (diffHours < 24) return `${diffHours}h ago`;
  if (diffDays < 7) return `${diffDays}d ago`;

  return target.toLocaleString();
}

export function formatBytes(bytes = 0): string {
  const normalized = Math.max(bytes, 0);
  if (normalized === 0) return '0 Bytes';
  const k = 1024;
  const sizes = ['Bytes', 'KB', 'MB', 'GB'];
  let i = Math.min(sizes.length - 1, Math.floor(Math.log(normalized) / Math.log(k)));
  let value = normalized / Math.pow(k, i);
  if (value >= 1000 && i < sizes.length - 1) {
    i += 1;
    value = normalized / Math.pow(k, i);
  }
  return `${Math.round(value * 100) / 100} ${sizes[i]}`;
}

export function formatTokenCount(count?: number): string {
  if (!count) return '';
  if (count < 1000) return `${count}t`;
  return `${(count / 1000).toFixed(1)}kt`;
}

const BYTE_UNITS: Record<string, number> = {
  b: 1,
  byte: 1,
  bytes: 1,
  kb: 1024,
  kib: 1024,
  mb: 1024 ** 2,
  mib: 1024 ** 2,
  gb: 1024 ** 3,
  gib: 1024 ** 3,
  tb: 1024 ** 4,
  tib: 1024 ** 4,
};

export function parseByteSize(size?: string): number {
  if (!size) return 0;
  const match = size.trim().match(/^([0-9]+(?:\.[0-9]+)?)\s*([a-zA-Z]+)?$/);
  if (!match) return 0;
  const value = Number.parseFloat(match[1]);
  if (Number.isNaN(value)) return 0;
  const unit = (match[2] || 'b').toLowerCase();
  return value * (BYTE_UNITS[unit] ?? 1);
}
