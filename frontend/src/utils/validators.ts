import { z } from 'zod'

export const loginSchema = z.object({
  email: z.string().email('Geçerli bir e-posta adresi giriniz'),
  password: z.string().min(6, 'Şifre en az 6 karakter olmalıdır'),
  rememberMe: z.boolean().optional(),
})

export const forgotPasswordSchema = z.object({
  email: z.string().email('Geçerli bir e-posta adresi giriniz'),
})

export const resetPasswordSchema = z
  .object({
    password: z.string().min(6, 'Şifre en az 6 karakter olmalıdır'),
    confirmPassword: z.string().min(6, 'Şifre tekrarı en az 6 karakter olmalıdır'),
  })
  .refine((data) => data.password === data.confirmPassword, {
    message: 'Şifreler eşleşmiyor',
    path: ['confirmPassword'],
  })

export const createAccountSchema = z.object({
  account_type: z.enum(['ANABAYI', 'BAYI', 'MUSTERI'], {
    required_error: 'Hesap türü seçiniz',
  }),
  parent_id: z.number().optional().nullable(),
  company_name: z.string().min(2, 'Şirket adı en az 2 karakter olmalıdır'),
  company_code: z.string().min(2, 'Şirket kodu en az 2 karakter olmalıdır'),
  tax_number: z.string().min(10, 'Vergi numarası en az 10 karakter olmalıdır'),
  tax_office: z.string().min(2, 'Vergi dairesi en az 2 karakter olmalıdır'),
  authorized_person: z.string().min(2, 'Yetkili kişi adı en az 2 karakter olmalıdır'),
  phone: z.string().min(10, 'Geçerli bir telefon numarası giriniz'),
  mobile: z.string().min(10, 'Geçerli bir cep telefonu giriniz'),
  email: z.string().email('Geçerli bir e-posta adresi giriniz'),
  address: z.string().min(5, 'Adres en az 5 karakter olmalıdır'),
  city: z.string().min(2, 'Şehir seçiniz'),
  district: z.string().min(2, 'İlçe seçiniz'),
  country: z.string().default('Türkiye'),
  status: z.enum(['active', 'inactive', 'suspended']).default('active'),
})

export const updateUserSchema = z.object({
  first_name: z.string().min(2, 'Ad en az 2 karakter olmalıdır'),
  last_name: z.string().min(2, 'Soyad en az 2 karakter olmalıdır'),
  email: z.string().email('Geçerli bir e-posta adresi giriniz'),
  phone: z.string().min(10, 'Geçerli bir telefon numarası giriniz'),
  role: z.enum(['owner', 'admin', 'operator', 'readonly'], {
    required_error: 'Kullanıcı rolü seçiniz',
  }),
  status: z.enum(['active', 'inactive', 'suspended']).optional(),
})

export const transferSMSSchema = z.object({
  to_account_id: z.number({ required_error: 'Alıcı hesap seçiniz' }),
  credit_type: z.enum(['sms', 'red_sms'], {
    required_error: 'Kredi türü seçiniz',
  }),
  amount: z.number().min(1, 'Miktar en az 1 olmalıdır'),
  description: z.string().optional(),
})

export const sendSMSSchema = z.object({
  sender_id: z.string().min(1, 'Gönderici ID seçiniz'),
  recipient: z
    .string()
    .min(10, 'Geçerli bir telefon numarası giriniz')
    .regex(/^0[0-9]{10}$/, 'Geçerli bir Türk telefon numarası giriniz'),
  message: z.string().min(1, 'Mesaj boş olamaz').max(1600, 'Mesaj çok uzun'),
  is_flash: z.boolean().optional(),
  scheduled_at: z.string().optional(),
})

export const contactSchema = z.object({
  first_name: z.string().min(2, 'Ad en az 2 karakter olmalıdır'),
  last_name: z.string().min(2, 'Soyad en az 2 karakter olmalıdır'),
  phone: z
    .string()
    .min(10, 'Geçerli bir telefon numarası giriniz')
    .regex(/^0[0-9]{10}$/, 'Geçerli bir Türk telefon numarası giriniz'),
  email: z.string().email('Geçerli bir e-posta adresi giriniz').optional().or(z.literal('')),
  tags: z.string().optional(),
})

export const templateSchema = z.object({
  name: z.string().min(2, 'Şablon adı en az 2 karakter olmalıdır'),
  content: z.string().min(5, 'İçerik en az 5 karakter olmalıdır').max(1600, 'İçerik çok uzun'),
  variables: z.string().optional(),
})
