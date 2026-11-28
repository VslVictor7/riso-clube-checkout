import type { Ref } from 'react'
import { SessionPanel, useSession } from '../auth/session-panel'
import type { Product } from '../../shared/api/generated'
import { CheckoutForm } from './checkout-form'

type Props = {
  dialogRef: Ref<HTMLDialogElement>
  product?: Product
}

export function CheckoutDialog({ dialogRef, product }: Props) {
  const session = useSession()
  const user = session.data

  return (
    <dialog
      ref={dialogRef}
      className="store-dialog"
      aria-labelledby="checkout-title"
    >
      <div className="flex items-center justify-between gap-4 border-b border-line px-4 py-3 sm:px-6">
        <h2 className="eyebrow" id="checkout-title">Checkout Pix</h2>
        <form method="dialog">
          <button className="min-h-10 cursor-pointer text-sm font-semibold underline underline-offset-4" type="submit">Fechar</button>
        </form>
      </div>
      {product && (
        <div className="grid gap-5 p-4 sm:p-6">
          <h3 className="border-b border-line pb-3 font-display text-2xl">{product.name}</h3>
          <SessionPanel session={session}>
            {user && (
              <CheckoutForm
                key={`${user.id}:${product.id}`}
                userId={user.id}
                product={product}
                onUnauthorized={() => void session.refetch()}
              />
            )}
          </SessionPanel>
        </div>
      )}
    </dialog>
  )
}
