import { useController } from './useController'
import FreeProductCard from './components/FreeProductCard'

export default defineComponent({
	setup() {
		const { freeProducts, handleOpenApplyModal } = useController()
		return () => (
			<div class="w-full max-w-[160rem] mx-auto p-[2rem]">
				<div class="bg-[var(--content-bg-base)] rounded-[0.6rem] p-[2.4rem]">
					<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
						{freeProducts.value.map((product) => (
							<FreeProductCard key={product.pid} product={product} onApply={() => handleOpenApplyModal(product)} />
						))}
					</div>
				</div>
			</div>
		)
	},
})
