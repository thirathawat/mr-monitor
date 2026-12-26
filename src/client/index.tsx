import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import App from 'modules/root/pages/App';
import { ROOT_ELEMENT_ID } from './constants';
import './styles/tokens.css';
import './styles/base.css';

const root = document.getElementById(ROOT_ELEMENT_ID);
if (!root) {
  throw new Error(`index.html has no #${ROOT_ELEMENT_ID} element`);
}

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
