import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? (title.includes('Mysticora') ? title : `${title} · Mysticora`) : 'Mysticora'),
    progress: {
        color: '#b45309',
    },
});
