'use client'
import { useState, useEffect } from 'react';

type Account = {
  Id: number
  FirstName: string
  LastName: string
  Number: number
  Balance: number
}


export default function Home() {
  const [accounts, setAccounts] = useState<Account[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('http://localhost:3001/account')
      .then(r => r.json())
      .then(data => {
        // 后端目前返回单个 Account 对象，包成数组后才能 map
        setAccounts([data])
        setLoading(false)
      })
      .catch(err => {
        setLoading(false)
      })
  }, [])


  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-zinc-50 font-sans dark:bg-black">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-white dark:bg-black sm:items-start">
        <h1 className="text-4xl font-bold text-zinc-900 dark:text-zinc-50">
          GoBank
        </h1>

        {/* 在这里写前后端对接：fetch('/account') → setState → 渲染 */}
        <div className="w-full">
          <h2 className="text-lg font-semibold text-zinc-800 dark:text-zinc-200 mb-3">
            账户列表
          </h2>
          {loading ? (
            <p className="text-zinc-500 dark:text-zinc-400">加载中...</p>
          ) : accounts.length === 0 ? (
            <p className="text-zinc-500 dark:text-zinc-400">暂无数据</p>
          ) : (
            <ul className="space-y-2">
              {accounts.map(acc => (
                <li
                  key={acc.Id}
                  className="border border-zinc-200 dark:border-zinc-800 rounded p-3 flex justify-between"
                >
                  <span>{acc.FirstName} {acc.LastName}</span>
                  <span>账号: {acc.Number}</span>
                  <span>余额: {acc.Balance}</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      </main>
    </div>
  );
}
