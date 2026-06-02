import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { linksApi, type Link } from '../api/links'

export default function Dashboard() {
  const qc = useQueryClient()
  const [url, setUrl] = useState('')
  const [title, setTitle] = useState('')

  const { data: links, isLoading } = useQuery({
    queryKey: ['links'],
    queryFn: linksApi.list,
  })

  const shorten = useMutation({
    mutationFn: linksApi.shorten,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['links'] })
      setUrl('')
      setTitle('')
    },
  })

  return (
    <div className="max-w-2xl mx-auto p-6 space-y-8">
      <h1 className="text-2xl font-bold text-gray-900">LinkVault</h1>

      {/* Create form */}
      <div className="bg-white rounded-xl border border-gray-200 p-6 space-y-4">
        <h2 className="font-semibold text-gray-700">Shorten a URL</h2>
        <input
          className="w-full border rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
          placeholder="https://your-long-url.com/very/long/path"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
        />
        <input
          className="w-full border rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
          placeholder="Title (optional)"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        <button
          onClick={() => shorten.mutate({ original_url: url, title })}
          disabled={!url || shorten.isPending}
          className="w-full bg-indigo-600 text-white py-2 rounded-lg text-sm font-medium hover:bg-indigo-700 disabled:opacity-50 transition"
        >
          {shorten.isPending ? 'Creating…' : 'Shorten →'}
        </button>
      </div>

      {/* Links list */}
      <div className="space-y-3">
        {isLoading && <p className="text-sm text-gray-400">Loading…</p>}
        {links?.map((link: Link) => (
          <div key={link.id} className="bg-white rounded-xl border border-gray-200 p-4 flex items-center justify-between">
            <div className="space-y-1 min-w-0">
              <p className="font-medium text-sm text-gray-900 truncate">{link.title || link.original_url}</p>
              
                href={`http://localhost:8080/${link.short_code}`}
                target="_blank"
                rel="noreferrer"
                className="text-indigo-600 text-sm hover:underline"
              >
                lnk/{link.short_code}
              </a>
            </div>
            <span className="ml-4 shrink-0 bg-gray-100 text-gray-600 text-xs font-medium px-2 py-1 rounded-full">
              {link.click_count} clicks
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}