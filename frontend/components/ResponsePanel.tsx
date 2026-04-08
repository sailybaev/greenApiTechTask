'use client'

type Status = 'idle' | 'loading' | 'success' | 'error'

const dotColor: Record<Status, string> = {
	idle: 'bg-gray-300',
	loading: 'bg-amber-400 animate-pulse',
	success: 'bg-green-500',
	error: 'bg-red-500'
}

export default function ResponsePanel({
	value,
	status
}: {
	value: string
	status: Status
}) {
	return (
		<div className='flex flex-col h-full'>
			<div className='flex items-center gap-2 mb-3'>
				<span className={`w-2 h-2 rounded-full ${dotColor[status]}`} />
				<span className='text-xs font-semibold text-gray-400 uppercase tracking-widest'>
					Ответ
				</span>
			</div>
			<textarea
				readOnly
				value={value}
				placeholder='Response will appear here'
				className='flex-1 min-h-130 resize-none rounded-xl border border-gray-200 bg-gray-50 p-4 font-mono text-sm text-gray-800 outline-none'
			/>
		</div>
	)
}
