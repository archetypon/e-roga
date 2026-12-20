import { config } from '@vue/test-utils';
import { VueQueryPlugin, QueryClient } from '@tanstack/vue-query';
import { beforeEach } from 'vitest';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
    },
  },
});

config.global.plugins.push([VueQueryPlugin, { queryClient }]);

beforeEach(() => {
  queryClient.clear();
});
