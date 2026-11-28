import { fail } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';
import { ReportError, MSG_NOT_SENT, sendReport } from '$lib/api/report';
import { errorCount, validate, valuesFromForm } from '$lib/report/form';
import type { Actions } from './$types';

export const actions: Actions = {
	// The report is never logged (PRD, Reports).
	report: async ({ request, fetch, getClientAddress }) => {
		const data = await request.formData();
		// the honeypot is filled by bots only: answer as if it was sent
		if (String(data.get('website') ?? '')) {
			return { sent: true };
		}

		const values = valuesFromForm(data);
		const errors = validate(values);
		if (errorCount(errors)) {
			return fail(400, { values, errors, message: '' });
		}

		try {
			await sendReport(
				fetch,
				env.API_SERVER_URL ?? 'http://localhost:7988',
				values,
				getClientAddress(),
				request.headers.get('user-agent') ?? ''
			);
			return { sent: true };
		} catch (err) {
			if (err instanceof ReportError) {
				return fail(err.status, { values, errors: err.fields, message: err.message });
			}
			console.error('Failed to send the report');
			return fail(502, { values, errors: {}, message: MSG_NOT_SENT });
		}
	}
};
