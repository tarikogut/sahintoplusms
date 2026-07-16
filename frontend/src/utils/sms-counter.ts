const GSM_BASIC_CHARSET = "@£$¥èéùìòÇØøÅåΔ_ΦΓΛΩΠΣΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const GSM_EXTENDED_CHARSET = "€{}[~]|\\^ÀÁÂÃÄÇÈÉÊËÌÍÎÏÑÒÓÔÕÖÙÚÛÜ§£¥¿ÀÁÂÃÄÅÇÉÊËÌÍÎÏÑÒÓÔÖØÙÚÛÜ"
const GSM_BASIC_CHARS = new Set(GSM_BASIC_CHARSET.split(""))
const GSM_EXTENDED_CHARS = new Set(GSM_EXTENDED_CHARSET.split(""))

export interface SMSCountResult {
  charCount: number
  maxLength: number
  parts: number
  isUnicode: boolean
  encoding: "GSM-7" | "UCS-2"
  encodingBits: number
  segmentsInfo: { segment: number; chars: number }[]
}

const isGSM7Char = (char: string): boolean => {
  if (GSM_BASIC_CHARS.has(char)) return true
  if (GSM_EXTENDED_CHARS.has(char)) return true
  if (char.charCodeAt(0) > 127) return false
  return false
}

const isGSM7 = (text: string): boolean => {
  for (const char of text) {
    if (!isGSM7Char(char)) return false
  }
  return true
}

const countGSM7Chars = (text: string): number => {
  let count = 0
  for (const char of text) {
    if (GSM_EXTENDED_CHARS.has(char)) {
      count += 2
    } else {
      count += 1
    }
  }
  return count
}

export const countSMS = (text: string): SMSCountResult => {
  const charCount = text.length
  const unicode = !isGSM7(text)

  if (unicode) {
    const maxLength = 70
    const parts = Math.ceil(charCount / maxLength)
    return {
      charCount,
      maxLength,
      parts,
      isUnicode: true,
      encoding: "UCS-2",
      encodingBits: 16,
      segmentsInfo: Array.from({ length: parts }, (_, i) => ({
        segment: i + 1,
        chars: Math.min(maxLength, charCount - i * maxLength),
      })),
    }
  }

  const gsm7CharCount = countGSM7Chars(text)
  const singlePartMax = 160
  const multiPartMax = 153
  const parts = gsm7CharCount <= singlePartMax ? 1 : Math.ceil(gsm7CharCount / multiPartMax)

  const segmentsInfo: { segment: number; chars: number }[] = []
  if (parts === 1) {
    segmentsInfo.push({ segment: 1, chars: gsm7CharCount })
  } else {
    let remaining = gsm7CharCount
    for (let i = 0; i < parts; i++) {
      const segChars = Math.min(multiPartMax, remaining)
      segmentsInfo.push({ segment: i + 1, chars: segChars })
      remaining -= segChars
    }
  }

  return {
    charCount: gsm7CharCount,
    maxLength: singlePartMax,
    parts,
    isUnicode: false,
    encoding: "GSM-7",
    encodingBits: 7,
    segmentsInfo,
  }
}

export const getCharacterCount = (text: string): number => {
  if (isGSM7(text)) {
    return countGSM7Chars(text)
  }
  return text.length
}
