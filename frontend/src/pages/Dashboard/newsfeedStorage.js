// Mỗi thao tác đọc bản mới nhất và lưu trong cùng giao dịch để tránh ghi đè giữa các tab.
const openStore = () => new Promise((resolve, reject) => {
  const request = indexedDB.open('dezon-newsfeed', 1)
  request.onupgradeneeded = () => request.result.createObjectStore('feeds')
  request.onsuccess = () => resolve(request.result)
  request.onerror = () => reject(request.error)
})

export function emptyFeed() {
  return { posts: [], followed: [], draft: null }
}

export async function accessFeed(key, update) {
  const db = await openStore()
  try {
    return await new Promise((resolve, reject) => {
      const tx = db.transaction('feeds', update ? 'readwrite' : 'readonly')
      const store = tx.objectStore('feeds')
      const read = store.get(key)
      let result
      let failure
      read.onsuccess = () => {
        try {
          result = read.result ?? emptyFeed()
          if (update) {
            result = update(result)
            store.put(result, key)
          }
        } catch (error) {
          failure = error
          tx.abort()
        }
      }
      tx.oncomplete = () => resolve(result)
      tx.onabort = () => reject(failure || tx.error || new Error('Không lưu được dữ liệu.'))
    })
  } finally {
    db.close()
  }
}
