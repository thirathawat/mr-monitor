import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import ApiError from 'modules/api/utils/ApiError';

describe('<ProblemNotice />', async () => {
  const onRetrySpy = vi.fn();
  const { default: ProblemNotice } = await import('.');

  describe.each`
    error                                    | title                                        | help
    ${new ApiError('GITLAB_TOKEN_REJECTED')} | ${'GitLab rejected the token'}               | ${'read_api'}
    ${new ApiError('GITLAB_ACCESS_DENIED')}  | ${'The token may not read merge requests'}   | ${'read_api'}
    ${new ApiError('GITLAB_UNAVAILABLE')}    | ${'GitLab did not answer'}                   | ${'GITLAB_URL'}
    ${new ApiError('GITLAB_QUERY_REFUSED')}  | ${'This GitLab does not support a question'} | ${'too old'}
    ${new ApiError('NO_REPLY')}              | ${'MR Monitor did not reply'}                | ${'still running'}
    ${new ApiError('UNEXPECTED')}            | ${'Something went wrong'}                    | ${'output'}
    ${new Error('broken')}                   | ${'Something went wrong'}                    | ${'output'}
  `('error = $error.message', ({ error, title, help }) => {
    describe('display', () => {
      it('should say what happened and what to do', () => {
        render(
          <ProblemNotice
            error={error}
            isRetrying={false}
            onRetry={onRetrySpy}
          />,
        );

        const text = screen.getByRole('alert').textContent;
        expect(text).toContain(title);
        expect(text).toContain(help);
      });
    });
  });

  describe('normal behavior', () => {
    describe('event', () => {
      it('should try again once for a click', async () => {
        render(
          <ProblemNotice
            error={new Error('broken')}
            isRetrying={false}
            onRetry={onRetrySpy}
          />,
        );

        await userEvent.click(
          screen.getByRole('button', { name: 'Try again' }),
        );

        expect(onRetrySpy).toHaveBeenCalledOnce();
      });
    });
  });

  describe('a retry is under way', () => {
    describe('display', () => {
      it('should offer no second one', () => {
        render(
          <ProblemNotice
            error={new Error('broken')}
            isRetrying
            onRetry={onRetrySpy}
          />,
        );

        expect(
          screen.getByRole<HTMLButtonElement>('button', {
            name: 'Trying again…',
          }).disabled,
        ).toBe(true);
      });
    });
  });
});
