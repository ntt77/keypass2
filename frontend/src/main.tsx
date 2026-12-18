import React from 'react';
import { createRoot } from 'react-dom/client';
import './index.css';
import App from './App';
import { DatabaseDialog } from './components/DatabaseDialog';
import { PreferencesDialog } from './components/PreferencesDialog';

const container = document.getElementById('root');
const root = createRoot(container!);
const view = new URLSearchParams(window.location.search).get('view');

const renderView = () => {
  if (view === 'database') return <DatabaseDialog />;
  if (view === 'preferences') return <PreferencesDialog />;
  return <App />;
};

root.render(
  <React.StrictMode>
    {renderView()}
  </React.StrictMode>,
);
