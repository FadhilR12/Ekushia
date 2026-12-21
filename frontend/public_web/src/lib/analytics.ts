// Google Analytics 4: counts visits to the public web.
//
// Loaded only when PUBLIC_GA_ID is set. It sees page views (GA4 enhanced
// measurement also follows client-side navigation), never the checked input:
// the check and report forms are POSTed form actions, so their values are
// never part of a URL that the tag reads.

const GA_ID_PATTERN = /^G-[A-Z0-9]+$/;

export function startAnalytics(id: string | undefined): void {
	if (!id || !GA_ID_PATTERN.test(id) || window.gtag) return;

	window.dataLayer = window.dataLayer || [];
	window.gtag = function gtag() {
		// gtag.js reads the arguments object itself, not an array
		// eslint-disable-next-line prefer-rest-params
		window.dataLayer.push(arguments);
	};
	window.gtag('js', new Date());
	window.gtag('config', id);

	const script = document.createElement('script');
	script.async = true;
	script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(id)}`;
	document.head.appendChild(script);
}
