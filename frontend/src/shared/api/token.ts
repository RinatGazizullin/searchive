const TOKEN_KEY = 'searchive_token'

let cached: string | null = localStorage.getItem(TOKEN_KEY)

export function getToken(): string | null {
  return cached
}

export function setToken(token: string | null): void {
  cached = token
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}