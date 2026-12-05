import { error } from '@sveltejs/kit';
import { api } from '$lib/api';
import type { PageLoad } from './$types';
import type { AppGroup, BookmarkGroup, Startpage } from '$lib/types';

export const load: PageLoad = async ({ fetch, params }) => {
    const { slug } = params;

    const [startpage, apps, bookmarks] = await Promise.all([
        api(fetch, 'GET', `startpage/${slug}`),
        api(fetch, 'GET', 'apps'),
        api(fetch, 'GET', 'bookmarks')
    ]);

    if (await startpage.status !== 200) {
        let data = await startpage.json();
        throw error(startpage.status, data.status);
    }

    return {
        startpage: (await startpage.json() as Startpage),
        apps: (await apps.json() as AppGroup[]),
        globalBookmarks: (await bookmarks.json() as BookmarkGroup[]),
        slug
    }

};