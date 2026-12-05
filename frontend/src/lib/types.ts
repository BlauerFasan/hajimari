// API types, mirroring the JSON of the Go types in internal/models.
// Keep both in sync: a renamed field there must be renamed here.

export type ReplicaInfo = {
	total: number;
	available: number;
	pctReady: number;
};

export type App = {
	name: string;
	icon: string;
	url: string;
	info: string;
	targetBlank: boolean;
	replicas: ReplicaInfo;
};

export type AppGroup = {
	group: string;
	apps: App[];
};

export type Bookmark = {
	name: string;
	icon: string;
	url: string;
	targetBlank: boolean;
};

export type BookmarkGroup = {
	group: string;
	bookmarks: Bookmark[];
};

export type SearchProvider = {
	name: string;
	token: string;
	icon: string;
	searchUrl: string;
	url: string;
};

export type Theme = {
	name: string;
	backgroundColor: string;
	primaryColor: string;
	accentColor: string;
};

export type Startpage = {
	id?: string;
	name: string;
	title: string;
	lightTheme: string;
	darkTheme: string;
	customThemes: Theme[];
	showSearch: boolean;
	showGreeting: boolean;
	showApps: boolean;
	showAppGroups: boolean;
	showAppUrls: boolean;
	showAppInfo: boolean;
	showAppStatus: boolean;
	defaultAppIcon: string;
	showBookmarks: boolean;
	showGlobalBookmarks: boolean;
	showBookmarkGroups: boolean;
	alwaysTargetBlank: boolean;
	defaultSearchProvider: string;
	searchProviders: SearchProvider[];
	bookmarks: BookmarkGroup[];
	/** Deprecated */
	groups?: Record<string, unknown>[];
};
