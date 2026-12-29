/*
Copyright 2026 The Karmada Authors.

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

import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';
import { EmptyState, ErrorState, LoadingState } from './index';

vi.mock('@/utils/i18n', () => ({
  default: { t: (_key: string, fallback: string) => fallback },
}));

describe('LoadingState', () => {
  it('is announced as a status with a text label', () => {
    const html = renderToStaticMarkup(<LoadingState />);

    expect(html).toContain('role="status"');
    expect(html).toContain('加载中');
  });
});

describe('EmptyState', () => {
  it('shows the default title and no empty slots', () => {
    const html = renderToStaticMarkup(<EmptyState />);

    expect(html).toContain('暂无数据');
    expect(html.match(/<p[ >]/g)).toHaveLength(1);
  });

  it('shows a custom title, description and action', () => {
    const html = renderToStaticMarkup(
      <EmptyState
        title="No clusters"
        description="Join one to start"
        action={<button type="button">Join</button>}
      />,
    );

    expect(html).toContain('No clusters');
    expect(html).toContain('Join one to start');
    expect(html).toContain('Join</button>');
  });
});

describe('ErrorState', () => {
  it('is announced as an alert, without a retry button by default', () => {
    const html = renderToStaticMarkup(<ErrorState />);

    expect(html).toContain('role="alert"');
    expect(html).toContain('加载失败');
    expect(html).not.toContain('<button');
  });

  it('offers a retry button when it can retry', () => {
    const html = renderToStaticMarkup(<ErrorState onRetry={() => {}} />);

    expect(html).toContain('<button type="button"');
    expect(html).toContain('重试');
  });
});
