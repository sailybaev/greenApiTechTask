import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
	title: 'Alikhan SAilybaev greenapi tech task'
}

export default function RootLayout({
	children
}: {
	children: React.ReactNode
}) {
	return (
		<html lang='en'>
			<body className='min-h-screen bg-gray-100 font-sans antialiased'>
				{children}
			</body>
		</html>
	)
}
