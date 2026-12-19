import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
    API_HOST: {},
    TURNSTILE_SITEKEY: {
        public: true
    }
});