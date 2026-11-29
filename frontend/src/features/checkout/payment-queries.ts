import { getGetPaymentQueryKey, getListPaymentsQueryKey } from '../../shared/api/generated'

export const paymentHistoryKey = (userId: number) => [...getListPaymentsQueryKey(), userId] as const
export const paymentDetailKey = (userId: number, id: string) => [...getGetPaymentQueryKey(id), userId] as const
