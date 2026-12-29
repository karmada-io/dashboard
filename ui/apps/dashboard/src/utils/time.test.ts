/*
Copyright 2025 The Karmada Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest';
import dayjs from 'dayjs';
import duration from 'dayjs/plugin/duration';
import relativeTime from 'dayjs/plugin/relativeTime';
import utc from 'dayjs/plugin/utc';
import { calculateDuration } from './time';

// Extend dayjs with required plugins
dayjs.extend(duration);
dayjs.extend(relativeTime);
dayjs.extend(utc);

describe('calculateDuration', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('returns "-" for undefined input', () => {
    expect(calculateDuration(undefined)).toBe('-');
  });

  it('returns "-" for empty string input', () => {
    expect(calculateDuration('')).toBe('-');
  });

  it('returns "-" for null input', () => {
    expect(calculateDuration(null as unknown as string | undefined)).toBe('-');
  });

  it('calculates duration from a past timestamp (1 hour)', () => {
    // Use Date constructor with UTC string for timezone independence
    vi.setSystemTime(new Date('2025-01-01T12:00:00Z'));

    const startTime = '2025-01-01T11:00:00Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('an hour');
  });

  it('calculates duration correctly for a few minutes', () => {
    vi.setSystemTime(new Date('2025-01-01T12:00:00Z'));

    const startTime = '2025-01-01T11:55:00Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('5 minutes');
  });

  it('calculates duration correctly for days', () => {
    vi.setSystemTime(new Date('2025-01-10T12:00:00Z'));

    const startTime = '2025-01-08T12:00:00Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('2 days');
  });

  it('returns "a few seconds" for very recent times', () => {
    vi.setSystemTime(new Date('2025-01-01T12:00:00Z'));

    const startTime = '2025-01-01T11:59:58Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('a few seconds');
  });

  it('handles ISO 8601 timestamp format', () => {
    vi.setSystemTime(new Date('2025-01-01T12:00:00Z'));

    const startTime = '2025-01-01T11:00:00Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('an hour');
  });

  it('handles 30 minutes duration', () => {
    vi.setSystemTime(new Date('2025-01-01T12:00:00Z'));

    const startTime = '2025-01-01T11:30:00Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('30 minutes');
  });

  it('calculates correctly for durations exactly at hour boundary', () => {
    vi.setSystemTime(new Date('2025-01-01T13:00:00Z'));

    const startTime = '2025-01-01T12:00:00Z';
    const result = calculateDuration(startTime);

    expect(result).toBe('an hour');
  });
});