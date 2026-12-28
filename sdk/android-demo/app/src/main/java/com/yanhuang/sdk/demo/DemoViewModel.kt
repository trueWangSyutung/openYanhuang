package com.yanhuang.sdk.demo

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.yanhuang.sdk.demo.data.AppState
import com.yanhuang.sdk.demo.data.DemoRepository
import com.yanhuang.sdk.demo.data.Order
import com.yanhuang.sdk.demo.data.Product
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class DemoViewModel(private val repository: DemoRepository) : ViewModel() {
    private val _state = MutableStateFlow(repository.snapshot())
    val state: StateFlow<AppState> = _state.asStateFlow()

    init {
        refreshConfig(showLoading = false)
    }

    fun refreshConfig(showLoading: Boolean = true) {
        viewModelScope.launch {
            if (showLoading) update { copy(loading = true, error = null) }
            try {
                withContext(Dispatchers.IO) { repository.fetchGroupConfig() }
                update { repository.snapshot().copy(loading = false, error = null) }
                repository.appendLog("远程配置刷新成功")
            } catch (error: Exception) {
                val message = error.message ?: "网络请求失败"
                repository.appendLog("配置刷新失败：$message")
                update { copy(loading = false, error = message) }
            }
        }
    }

    fun agreePrivacy() {
        repository.setPrivacy(true)
        update { repository.snapshot() }
        refreshConfig()
        viewModelScope.launch(Dispatchers.IO) {
            runCatching {
                repository.registerDevice()
                repository.heartbeat()
            }.onSuccess {
                repository.appendLog("设备注册与心跳成功")
            }.onFailure {
                repository.appendLog("设备同步失败：${it.message}")
            }
        }
    }

    fun revokePrivacy() {
        repository.setPrivacy(false)
        update { repository.snapshot() }
    }

    fun addProduct(product: Product) {
        repository.addToCart(product)
        update { repository.snapshot() }
        trackSafely(
            "demo.add_cart",
            mapOf("product_id" to product.id, "quantity" to 1, "amount" to product.price),
        )
    }

    fun updateQuantity(productId: String, quantity: Int) {
        repository.updateQuantity(productId, quantity)
        update { repository.snapshot() }
    }

    fun viewProduct(product: Product) {
        update { repository.snapshot() }
        trackSafely(
            "demo.product_view",
            mapOf("product_id" to product.id, "price" to product.price),
        )
    }

    fun checkout(): Order {
        val order = repository.checkout()
        update { repository.snapshot() }
        trackSafely(
            "demo.checkout_completed",
            mapOf("order_id" to order.id, "amount" to order.amount, "item_count" to order.items.sumOf { it.quantity }),
        )
        viewModelScope.launch(Dispatchers.IO) {
            val variant = repository.snapshot().variantId
            if (variant.isNotBlank()) {
                runCatching { repository.reportConversion(order.id, order.amount, variant) }
                    .onSuccess { repository.appendLog("实验指标上报成功 ${it.reportId}") }
                    .onFailure { repository.appendLog("实验指标上报失败：${it.message}") }
            }
        }
        return order
    }

    fun setNickname(value: String) {
        repository.setNickname(value)
        update { repository.snapshot() }
    }

    fun clearLogs() {
        repository.clearLogs()
        update { repository.snapshot() }
    }

    fun trackEvent(event: String, properties: Map<String, Any?> = emptyMap()) {
        trackSafely(event, properties)
    }

    fun trackScreen(name: String) {
        trackSafely("demo.screen_view", mapOf("screen" to name))
    }

    private fun trackSafely(event: String, properties: Map<String, Any?>) {
        viewModelScope.launch(Dispatchers.IO) {
            runCatching { repository.track(event, properties) }
                .onFailure { repository.appendLog("埋点异常 $event：${it.message}") }
        }
    }

    private fun update(transform: AppState.() -> AppState) {
        _state.value = _state.value.transform()
    }
}
