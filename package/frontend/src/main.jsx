import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import './ui/styles/fonts.generated.css';
import './ui/styles/tokens.css';
import './ui/styles/base.css';
import { App } from './ui/App.jsx';
import { start } from './bridge/session.js';

start();

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
