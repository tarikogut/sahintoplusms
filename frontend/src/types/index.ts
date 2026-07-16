export type AccountType = 'ANABAYI' | 'BAYI' | 'MUSTERI'
export type UserRole = 'owner' | 'admin' | 'operator' | 'readonly'
export type SMSStatus = 'pending' | 'sent' | 'delivered' | 'failed' | 'cancelled' | 'scheduled'
export type CreditType = 'sms' | 'red_sms'
export type TransactionStatus = 'pending' | 'completed' | 'cancelled'

export interface Account {
  id: number
  parent_id: number | null
  account_type: AccountType
  company_name: string
  company_code: string
  tax_number: string
  tax_office: string
  authorized_person: string
  phone: string
  mobile: string
  email: string
  address: string
  city: string
  district: string
  country: string
  status: string
  created_at: string
  updated_at: string
  children?: Account[]
  users?: User[]
  wallet?: Wallet
}

export interface User {
  id: number
  account_id: number
  email: string
  username?: string
  first_name: string
  last_name: string
  phone: string
  role: UserRole
  status: string
  two_fa_enabled: boolean
  last_login_at: string | null
  created_at: string
  updated_at: string
  account?: Account
}

export interface Wallet {
  id: number
  account_id: number
  sms_credit: number
  red_sms_credit: number
}

export interface WalletTransaction {
  id: number
  from_account_id: number
  to_account_id: number
  credit_type: CreditType
  amount: number
  description: string
  created_by: number
  status: TransactionStatus
  from_account?: Account
  to_account?: Account
  creator?: User
  created_at: string
}

export interface SMSMessage {
  id: number
  account_id: number
  sender_id: string
  recipient: string
  message: string
  status: SMSStatus
  batch_id: number | null
  scheduled_at: string | null
  sent_at: string | null
  delivered_at: string | null
  failed_at: string | null
  error_message: string
  provider_msg_id: string
  retry_count: number
  is_flash: boolean
  is_unicode: boolean
  parts: number
  cost: number
  created_at: string
}

export interface SMSBatch {
  id: number
  account_id: number
  name: string
  total_count: number
  sent_count: number
  failed_count: number
  status: SMSStatus
  created_at: string
}

export interface Contact {
  id: number
  account_id: number
  first_name: string
  last_name: string
  phone: string
  email: string
  tags: string
  groups?: Group[]
  created_at: string
}

export interface Group {
  id: number
  account_id: number
  name: string
  contacts?: Contact[]
  created_at: string
}

export interface SMSTemplate {
  id: number
  account_id: number
  name: string
  content: string
  variables: string
  created_at: string
}

export interface SenderID {
  id: number
  account_id: number
  name: string
  status: string
  created_at: string
}

export interface APIKey {
  id: number
  account_id: number
  user_id: number
  name: string
  is_active: boolean
  expires_at: string | null
  last_used_at: string | null
  created_at: string
}

export interface Notification {
  id: number
  title: string
  message: string
  type: string
  is_read: boolean
  created_at: string
}

export interface PaginatedResponse<T> {
  data: T[]
  page: number
  limit: number
  total: number
  total_pages: number
}

export interface DashboardStats {
  sms_balance: number
  red_sms_balance: number
  today_sms: number
  monthly_sms: number
  delivered_sms: number
  pending_sms: number
  failed_sms: number
  revenue: number
}

export interface SMSProvider {
  id: number
  name: string
  type: string
  is_active: boolean
  config: Record<string, unknown>
  created_at: string
}

export interface SMSEstimate {
  phone_count: number
  parts: number
  total_cost: number
  is_unicode: boolean
}
