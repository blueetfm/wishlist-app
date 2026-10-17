if (!process.env.NEXT_PUBLIC_API_BASE_URL) {
    throw new Error("Missing environment variable: NEXT_PUBLIC_API_BASE_URL")
}

export const API_BASE_URL:string = process.env.NEXT_PUBLIC_API_BASE_URL;