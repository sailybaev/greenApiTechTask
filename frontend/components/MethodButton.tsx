'use client'

type Props = {
  label: string
  loading?: boolean
  onClick: () => void
}

export default function MethodButton({ label, loading, onClick }: Props) {
  return (
    <button
      onClick={onClick}
      disabled={!!loading}
      className="w-full py-2 px-4 rounded-lg bg-green-600 hover:bg-green-700 text-white text-sm font-medium transition disabled:opacity-50 disabled:cursor-not-allowed"
    >
      {loading ? 'Loading...' : label}
    </button>
  )
}
