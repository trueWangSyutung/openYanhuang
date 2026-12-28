package com.yanhuang.sdk.demo.data

import androidx.compose.ui.graphics.Color

enum class Category(val label: String) {
    ALL("全部"),
    DIGITAL("数码"),
    HOME("家居"),
    APPAREL("服饰"),
    LIFESTYLE("生活方式"),
    TRAVEL("出行"),
}

data class Product(
    val id: String,
    val name: String,
    val category: Category,
    val description: String,
    val price: Double,
    val accent: Color,
)

data class CartItem(
    val product: Product,
    var quantity: Int,
) {
    val subtotal: Double get() = product.price * quantity
}

data class Order(
    val id: String,
    val items: List<CartItem>,
    val amount: Double,
    val createdAt: Long,
)

object ProductCatalog {
    val products = listOf(
        Product("sku-001", "云控咖啡杯", Category.LIFESTYLE, "支持配置文案与实验样式展示", 39.0, Color(0xFF1769AA)),
        Product("sku-002", "实验主题 T 恤", Category.APPAREL, "根据 AB 变体展示不同推荐话术", 99.0, Color(0xFF12B76A)),
        Product("sku-003", "灰度降噪耳机", Category.DIGITAL, "用于验证功能开关与价格文案", 299.0, Color(0xFF7A5AF8)),
        Product("sku-004", "配置台灯", Category.HOME, "展示远程配置与设备埋点联动", 169.0, Color(0xFFF59E0B)),
        Product("sku-005", "数据看板背包", Category.TRAVEL, "适合演示商品浏览和转化指标", 229.0, Color(0xFFEC4899)),
        Product("sku-006", "A/B 香薰机", Category.HOME, "用于创建订单转化实验", 139.0, Color(0xFF06B6D4)),
    )

    fun byId(id: String): Product = products.first { it.id == id }
}
