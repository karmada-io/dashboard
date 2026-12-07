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

import i18nInstance from '@/utils/i18n';
import { cn } from '@/utils/cn';
import { CircleAlert, Inbox, LoaderCircle } from 'lucide-react';
import type { ReactNode } from 'react';

// Shared loading, empty and error states, built on the design tokens (ui/DESIGN.md).
// Each one says what is happening in text, so the icon and colour are never the only signal.

const containerClassName =
  'flex w-full flex-col items-center justify-center gap-2 rounded-ds-comfortable bg-ds-bg-canvas px-4 py-10 text-center font-ds-sans shadow-ds-ring';
const titleClassName = 'm-0 text-sm font-semibold text-ds-text-primary';
const descriptionClassName = 'm-0 max-w-md text-sm text-ds-text-muted';

export interface LoadingStateProps {
  title?: ReactNode;
  className?: string;
}

export function LoadingState({ title, className }: LoadingStateProps) {
  return (
    <div role="status" className={cn(containerClassName, className)}>
      <LoaderCircle
        aria-hidden="true"
        className="size-6 text-ds-text-muted motion-safe:animate-spin"
      />
      <p className={descriptionClassName}>
        {title ?? i18nInstance.t('f013ea9dcba3f5ca1278aa850931fec8', '加载中')}
      </p>
    </div>
  );
}

export interface EmptyStateProps {
  title?: ReactNode;
  description?: ReactNode;
  /** What the user can do next, e.g. a "create" button. */
  action?: ReactNode;
  className?: string;
}

export function EmptyState({
  title,
  description,
  action,
  className,
}: EmptyStateProps) {
  return (
    <div className={cn(containerClassName, className)}>
      <Inbox aria-hidden="true" className="size-6 text-ds-text-muted" />
      <p className={titleClassName}>
        {title ??
          i18nInstance.t('21efd88b67a39834582ad99aabb9dc60', '暂无数据')}
      </p>
      {description && <p className={descriptionClassName}>{description}</p>}
      {action && <div className="mt-2">{action}</div>}
    </div>
  );
}

export interface ErrorStateProps {
  title?: ReactNode;
  description?: ReactNode;
  /** Shows a retry button when given. */
  onRetry?: () => void;
  className?: string;
}

export function ErrorState({
  title,
  description,
  onRetry,
  className,
}: ErrorStateProps) {
  return (
    <div role="alert" className={cn(containerClassName, className)}>
      <CircleAlert aria-hidden="true" className="size-6 text-ds-ship-text" />
      <p className={titleClassName}>
        {title ??
          i18nInstance.t('866b795eae73791792b09d33d6595fe5', '加载失败')}
      </p>
      <p className={descriptionClassName}>
        {description ??
          i18nInstance.t('10821483f08a3e21bf6c38762703ca2d', '请稍后重试')}
      </p>
      {onRetry && (
        <button
          type="button"
          onClick={onRetry}
          className="mt-2 cursor-pointer rounded-ds-standard border-0 bg-ds-text-primary px-4 py-2 text-sm font-medium text-ds-bg-canvas outline-none focus-visible:shadow-ds-focus-ring"
        >
          {i18nInstance.t('132c5cdcceb0f1f17c8c088a42959aa4', '重试')}
        </button>
      )}
    </div>
  );
}
