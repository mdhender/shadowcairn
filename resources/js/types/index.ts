import type { PageProps } from '@inertiajs/core';

export type Locale = 'en' | 'de';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
}

export interface SharedProps extends PageProps {
    name: string;
    status: string | null;
    locale: Locale;
    auth: {
        user: AuthUser | null;
    };
}
