export type Credentials = {
	idInstance: string
	apiTokenInstance: string
}

export type ApiResult = {
	data?: unknown
	error?: string
}

async function call(endpoint: string, body: unknown): Promise<ApiResult> {
	const res = await fetch(`/api${endpoint}`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	})
	return res.json()
}

export const greenAPI = {
	getSettings: (creds: Credentials) => call('/getSettings', creds),
	getStateInstance: (creds: Credentials) => call('/getStateInstance', creds),
	sendMessage: (creds: Credentials, chatId: string, message: string) =>
		call('/sendMessage', { ...creds, chatId, message }),
	sendFileByUrl: (
		creds: Credentials,
		chatId: string,
		urlFile: string,
		fileName: string
	) =>
		call('/sendFileByUrl', { ...creds, chatId, urlFile, fileName, caption: '' })
}
