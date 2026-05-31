const js = require('@eslint/js');
const globals = require('globals');

module.exports = [
    js.configs.recommended,
    // Node environment: config files
    {
        files: ['*.config.js', 'eslint.config.js'],
        languageOptions: {
            globals: globals.node,
        },
    },
    // Browser environment: client-side scripts
    {
        files: ['static/js/**/*.js'],
        languageOptions: {
            globals: globals.browser,
        },
    },
    // Browser + Node environment: Playwright test files
    {
        files: ['tests/**/*.js'],
        languageOptions: {
            globals: {
                ...globals.browser,
                ...globals.node,
            },
        },
    },
    {
        rules: {
            'no-unused-vars': 'error',
            'no-undef': 'error',
        },
    },
];
