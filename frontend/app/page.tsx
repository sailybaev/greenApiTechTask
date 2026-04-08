'use client'

import { useState } from 'react'
import { greenAPI, type ApiResult, type Credentials } from '@/lib/api'
import InputField from '@/components/InputField'
import MethodButton from '@/components/MethodButton'
import ResponsePanel from '@/components/ResponsePanel'

type Status = 'idle' | 'loading' | 'success' | 'error'

export default function Home() {
	const [idInstance, setIdInstance] = useState('')
	const [apiToken, setApiToken] = useState('')

	const [msgPhone, setMsgPhone] = useState('')
	const [msgText, setMsgText] = useState('')

	const [filePhone, setFilePhone] = useState('')
	const [fileUrl, setFileUrl] = useState('')
	const [fileName, setFileName] = useState('')

	const [response, setResponse] = useState('')
	const [status, setStatus] = useState<Status>('idle')
	const [active, setActive] = useState('')

	const creds: Credentials = { idInstance, apiTokenInstance: apiToken }

	async function run(key: string, fn: () => Promise<ApiResult>) {
		if (!idInstance || !apiToken) {
			setStatus('error')
			setResponse('idInstance and ApiTokenInstance are required')
			return
		}
		setActive(key)
		setStatus('loading')
		setResponse('')
		try {
			const res = await fn()
			if (res.error) {
				setStatus('error')
				setResponse(res.error)
			} else {
				setStatus('success')
				setResponse(JSON.stringify(res.data, null, 2))
			}
		} catch (e) {
			setStatus('error')
			setResponse(String(e))
		} finally {
			setActive('')
		}
	}

	return (
		<div className='flex flex-col min-h-screen bg-gray-100'>
			<main className='flex-1 flex justify-center p-8'>
				<div className='w-full max-w-5xl bg-white rounded-2xl shadow-sm border border-gray-100 p-8 grid grid-cols-1 md:grid-cols-2 gap-8'>
					<div className='flex flex-col gap-4'>
						<InputField
							label='idInstance'
							value={idInstance}
							onChange={setIdInstance}
							placeholder='1101234567'
						/>
						<InputField
							label='ApiTokenInstance'
							value={apiToken}
							onChange={setApiToken}
							placeholder='Your token'
						/>

						<hr className='border-gray-100' />

						<MethodButton
							label='getSettings'
							loading={active === 'getSettings'}
							onClick={() =>
								run('getSettings', () => greenAPI.getSettings(creds))
							}
						/>
						<MethodButton
							label='getStateInstance'
							loading={active === 'getStateInstance'}
							onClick={() =>
								run('getStateInstance', () => greenAPI.getStateInstance(creds))
							}
						/>

						<hr className='border-gray-100' />

						<InputField
							label='Phone'
							value={msgPhone}
							onChange={setMsgPhone}
							placeholder='77771234567'
						/>
						<InputField
							label='Message'
							value={msgText}
							onChange={setMsgText}
							placeholder='Salem!'
							multiline
						/>
						<MethodButton
							label='sendMessage'
							loading={active === 'sendMessage'}
							onClick={() =>
								run('sendMessage', () =>
									greenAPI.sendMessage(creds, `${msgPhone}@c.us`, msgText)
								)
							}
						/>

						<hr className='border-gray-100' />

						<InputField
							label='Phone'
							value={filePhone}
							onChange={setFilePhone}
							placeholder='77771234567'
						/>
						<InputField
							label='File URL'
							value={fileUrl}
							onChange={setFileUrl}
							placeholder='ssylka na file'
						/>
						<InputField
							label='File name'
							value={fileName}
							onChange={setFileName}
							placeholder='file.pdf'
						/>
						<MethodButton
							label='sendFileByUrl'
							loading={active === 'sendFileByUrl'}
							onClick={() =>
								run('sendFileByUrl', () =>
									greenAPI.sendFileByUrl(
										creds,
										`${filePhone}@c.us`,
										fileUrl,
										fileName || 'file'
									)
								)
							}
						/>
					</div>

					<ResponsePanel value={response} status={status} />
				</div>
			</main>
		</div>
	)
}
