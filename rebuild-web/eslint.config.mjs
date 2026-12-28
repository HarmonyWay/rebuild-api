import js from '@eslint/js';
import ts from 'typescript-eslint';
import hooks from 'eslint-plugin-react-hooks';
import a11y from 'eslint-plugin-jsx-a11y';
export default ts.config({ignores:['dist/**','node_modules/**','artifacts/**','test-results/**','*.mjs']},js.configs.recommended,...ts.configs.recommended,{files:['src/**/*.{ts,tsx}'],plugins:{'react-hooks':hooks,'jsx-a11y':a11y},rules:{...hooks.configs.recommended.rules,...a11y.configs.recommended.rules,'react-hooks/set-state-in-effect':'off'}},{languageOptions:{globals:{document:'readonly',window:'readonly',location:'readonly',matchMedia:'readonly',FormData:'readonly',TextEncoder:'readonly',HTMLButtonElement:'readonly',HTMLDialogElement:'readonly',console:'readonly'}}});
