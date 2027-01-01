import { defineStore, storeToRefs } from 'pinia'
import type { FreeProductItem } from '@/types/cert'
import { freeProductsData } from './certApply.data'

export const useCertApplyStore = defineStore('cert-apply-store', () => {
	// 免费证书数据
	const freeProducts = ref<FreeProductItem[]>(freeProductsData)

	return {
		freeProducts,
	}
})

/**
 * useStore
 * @description 组合式API使用store
 * @returns {object} store - 返回store对象
 */
export const useStore = () => {
	const store = useCertApplyStore()
	return { ...store, ...storeToRefs(store) }
}
