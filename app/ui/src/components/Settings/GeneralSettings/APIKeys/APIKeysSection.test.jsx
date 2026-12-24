import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fetchSettings } from '../../../../util/http/settings';
import AuthSettings from '../AuthSettings';

vi.mock('../../../../util/http/settings', () => ({ fetchSettings: vi.fn() }));
vi.mock('../../../../util/http/apiKeys', () => ({
  fetchAPIKeys: vi.fn(async () => []),
  createAPIKey: vi.fn(),
  deleteAPIKey: vi.fn(),
}));
vi.mock('../../../../hooks/useAppNotifications', () => ({
  useErrorNotification: vi.fn(),
  useSuccessNotification: vi.fn(),
}));
vi.mock('../../../../hooks/useDialogs/useDialogs', () => ({ default: () => ({ open: vi.fn() }) }));
vi.mock('../../../UIElements/XDataGrid/XDataGrid', () => ({
  default: ({ customActions }) => <div>{customActions}</div>,
}));

const NOTE = /Authentication is currently disabled/;

// saved: the value on the server, form: the switch on the page
const renderSection = async ({ saved, form }) => {
  fetchSettings.mockResolvedValue({ auth_enabled: saved });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  render(
    <QueryClientProvider client={queryClient}>
      <AuthSettings settings={{ auth_enabled: form }} handleChange={vi.fn()} />
    </QueryClientProvider>
  );
  await waitFor(() => expect(queryClient.getQueryData(['settings'])).toEqual({ auth_enabled: saved }));
};

const newKeyButton = () => screen.getByRole('button', { name: 'New API Key' });

describe('APIKeysSection', () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(cleanup);

  it.each([
    { saved: false, form: false },
    { saved: false, form: true },
  ])('refuses new keys while saved authentication is off (switch: $form)', async ({ saved, form }) => {
    await renderSection({ saved, form });

    expect(await screen.findByText(NOTE)).toBeTruthy();
    expect(newKeyButton().disabled).toBe(true);
  });

  it.each([
    { saved: true, form: true },
    { saved: true, form: false },
  ])('allows new keys while saved authentication is on (switch: $form)', async ({ saved, form }) => {
    await renderSection({ saved, form });

    await waitFor(() => expect(newKeyButton().disabled).toBe(false));
    expect(screen.queryByText(NOTE)).toBeNull();
  });
});
