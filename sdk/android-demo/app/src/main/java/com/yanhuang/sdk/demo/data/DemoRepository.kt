package com.yanhuang.sdk.demo.data

import android.content.Context
import com.yanhuang.sdk.demo.BuildConfig
import com.yanhuang.sdk.YanHuangClient
import com.yanhuang.sdk.YanHuangConfiguration
import com.yanhuang.sdk.model.DeviceProfile
import com.yanhuang.sdk.model.EventReportResult
import com.yanhuang.sdk.model.ExperimentMetricResult
import com.yanhuang.sdk.model.GroupConfigSnapshot
import com.yanhuang.sdk.model.TrackEvent
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.UUID
import org.json.JSONArray
import org.json.JSONObject

data class ConfigEntry(
    val type: String,
    val string: String,
    val boolean: Boolean,
    val int: Int,
    val double: Double,
)

data class AppState(
    val privacyAgreed: Boolean = false,
    val policyVersion: String = "",
    val deviceId: String = "",
    val nickname: String = "演示用户",
    val configVersion: Int = 0,
    val groupCode: String = "",
    val experimentId: String = "",
    val variantId: String = "",
    val configs: Map<String, ConfigEntry> = emptyMap(),
    val cart: List<CartItem> = emptyList(),
    val orders: List<Order> = emptyList(),
    val logs: List<String> = emptyList(),
    val loading: Boolean = false,
    val error: String? = null,
)

class DemoRepository(context: Context) {
    private val prefs = context.getSharedPreferences("yanhuang_demo_compose", Context.MODE_PRIVATE)
    private val timeFormat = SimpleDateFormat("HH:mm:ss", Locale.getDefault())

    val client: YanHuangClient by lazy {
        val profile = DeviceProfile.fromContext(context)
        val configuration = YanHuangConfiguration.builder(
            BuildConfig.SERVER_URL,
            BuildConfig.PROJECT_ID,
            BuildConfig.ENVIRONMENT,
            BuildConfig.APP_KEY,
            BuildConfig.PACKAGE_NAME,
            profile,
        ).groupCode(BuildConfig.GROUP_CODE).build()
        YanHuangClient(configuration).also {
            if (prefs.getBoolean("privacy_agreed", false)) {
                it.setPrivacy(true, prefs.getString("policy_version", "demo-2026-12"))
            }
        }
    }

    fun snapshot(): AppState = AppState(
        privacyAgreed = prefs.getBoolean("privacy_agreed", false),
        policyVersion = prefs.getString("policy_version", "").orEmpty(),
        deviceId = ensureDeviceId(),
        nickname = prefs.getString("nickname", "演示用户").orEmpty(),
        configVersion = prefs.getInt("config_version", 0),
        groupCode = prefs.getString("group_code", "").orEmpty(),
        experimentId = prefs.getString("experiment_id", "").orEmpty(),
        variantId = prefs.getString("variant_id", "").orEmpty(),
        configs = readConfigs(),
        cart = readCart(),
        orders = readOrders(),
        logs = readLogs(),
    )

    fun setPrivacy(agreed: Boolean, version: String = "demo-2026-12") {
        prefs.edit()
            .putBoolean("privacy_agreed", agreed)
            .putString("policy_version", if (agreed) version else "")
            .apply()
        if (agreed) {
            client.setPrivacy(true, version)
        } else {
            client.setPrivacy(false)
        }
    }

    fun setNickname(value: String) {
        prefs.edit().putString("nickname", value).apply()
    }

    fun applyConfig(snapshot: GroupConfigSnapshot) {
        val editor = prefs.edit()
        editor.putInt("config_version", snapshot.version)
        editor.putString("group_code", snapshot.groupCode)
        val configs = JSONObject()
        snapshot.configs.forEach { (key, value) ->
            configs.put(
                key,
                JSONObject()
                    .put("type", value.type)
                    .put("string", value.getString(""))
                    .put("boolean", value.getBoolean(false))
                    .put("int", value.getInt(0))
                    .put("double", value.getDouble(0.0)),
            )
        }
        editor.putString("configs", configs.toString())
        snapshot.experiment?.let {
            editor.putString("experiment_id", it.id)
            editor.putString("variant_id", it.variantId)
        }
        editor.apply()
    }

    fun addToCart(product: Product, quantity: Int = 1) {
        val items = readCart().toMutableList()
        val index = items.indexOfFirst { it.product.id == product.id }
        if (index >= 0) {
            items[index] = items[index].copy(quantity = items[index].quantity + quantity)
        } else {
            items += CartItem(product, quantity)
        }
        saveCart(items)
    }

    fun updateQuantity(productId: String, quantity: Int) {
        val items = readCart().toMutableList()
        if (quantity <= 0) {
            items.removeAll { it.product.id == productId }
        } else {
            items.replaceAll { if (it.product.id == productId) it.copy(quantity = quantity) else it }
        }
        saveCart(items)
    }

    fun checkout(): Order {
        val items = readCart()
        val order = Order(
            id = "order-${UUID.randomUUID().toString().take(8)}",
            items = items,
            amount = items.sumOf { it.subtotal },
            createdAt = System.currentTimeMillis(),
        )
        saveCart(emptyList())
        val orders = readOrders().toMutableList()
        orders.add(0, order)
        saveOrders(orders)
        return order
    }

    fun track(eventName: String, properties: Map<String, Any?> = emptyMap()) {
        if (!prefs.getBoolean("privacy_agreed", false)) {
            appendLog("已阻止上报 $eventName：尚未同意隐私政策")
            return
        }
        val payload = buildMap {
            put("source", "android-compose-demo")
            put("variant_id", prefs.getString("variant_id", "").orEmpty())
            properties.forEach { (key, value) -> put(key, value) }
        }
        val event = TrackEvent.builder(eventName)
            .eventTimeMillis(System.currentTimeMillis())
            .properties(payload)
            .build()
        try {
            val result = client.reportEvents(listOf(event))
            appendLog("埋点成功 $eventName accepted=${result.accepted}")
        } catch (error: Exception) {
            appendLog("埋点失败 $eventName：${error.message}")
            throw error
        }
    }

    fun reportConversion(reportId: String, value: Double, variantId: String): ExperimentMetricResult {
        if (!prefs.getBoolean("privacy_agreed", false) || BuildConfig.EXPERIMENT_ID.isBlank()) {
            error("当前实验配置不完整")
        }
        return client.reportExperimentMetric(
            com.yanhuang.sdk.model.ExperimentMetricInput.builder(
                BuildConfig.EXPERIMENT_ID,
                variantId,
                "demo_conversion",
                value,
            ).reportId(reportId).build(),
        )
    }

    fun registerDevice() {
        client.registerDevice(true)
    }

    fun heartbeat() {
        client.heartbeat()
    }

    fun fetchGroupConfig(): GroupConfigSnapshot {
        val snapshot = client.fetchGroupConfig(BuildConfig.GROUP_CODE)
        applyConfig(snapshot)
        return snapshot
    }

    fun string(key: String, fallback: String): String =
        readConfigs()[key]?.string?.takeIf { it.isNotBlank() } ?: fallback

    fun boolean(key: String, fallback: Boolean): Boolean =
        readConfigs()[key]?.boolean ?: fallback

    fun int(key: String, fallback: Int): Int =
        readConfigs()[key]?.int ?: fallback

    fun appendLog(message: String) {
        val logs = readLogs().toMutableList()
        logs.add(0, "[${timeFormat.format(Date())}] $message")
        while (logs.size > 60) logs.removeAt(logs.lastIndex)
        val array = JSONArray()
        logs.forEach(array::put)
        prefs.edit().putString("logs", array.toString()).apply()
    }

    fun clearLogs() {
        prefs.edit().remove("logs").apply()
    }

    private fun ensureDeviceId(): String {
        val existing = prefs.getString("device_id", "").orEmpty()
        if (existing.isNotBlank()) return existing
        val generated = "demo-${UUID.randomUUID().toString().take(8)}"
        prefs.edit().putString("device_id", generated).apply()
        return generated
    }

    private fun readConfigs(): Map<String, ConfigEntry> {
        val raw = prefs.getString("configs", "").orEmpty()
        if (raw.isBlank()) return emptyMap()
        return try {
            val root = JSONObject(raw)
            buildMap {
                val names = root.names() ?: return@buildMap
                for (i in 0 until names.length()) {
                    val key = names.getString(i)
                    val value = root.getJSONObject(key)
                    put(
                        key,
                        ConfigEntry(
                            type = value.optString("type"),
                            string = value.optString("string"),
                            boolean = value.optBoolean("boolean"),
                            int = value.optInt("int"),
                            double = value.optDouble("double"),
                        ),
                    )
                }
            }
        } catch (_: Exception) {
            emptyMap()
        }
    }

    private fun readCart(): List<CartItem> = readArray("cart") { entry ->
        CartItem(ProductCatalog.byId(entry.getString("productId")), entry.getInt("quantity"))
    }

    private fun saveCart(items: List<CartItem>) {
        writeArray("cart", items) { item ->
            JSONObject().put("productId", item.product.id).put("quantity", item.quantity)
        }
    }

    private fun readOrders(): List<Order> = readArray("orders") { entry ->
        val items = entry.getJSONArray("items").let { array ->
            (0 until array.length()).map { index ->
                val value = array.getJSONObject(index)
                CartItem(ProductCatalog.byId(value.getString("productId")), value.getInt("quantity"))
            }
        }
        Order(entry.getString("id"), items, entry.getDouble("amount"), entry.getLong("createdAt"))
    }

    private fun saveOrders(orders: List<Order>) {
        writeArray("orders", orders) { order ->
            val items = JSONArray()
            order.items.forEach {
                items.put(JSONObject().put("productId", it.product.id).put("quantity", it.quantity))
            }
            JSONObject()
                .put("id", order.id)
                .put("amount", order.amount)
                .put("createdAt", order.createdAt)
                .put("items", items)
        }
    }

    private fun readLogs(): List<String> = try {
        val array = JSONArray(prefs.getString("logs", "[]").orEmpty())
        (0 until array.length()).map(array::getString)
    } catch (_: Exception) {
        emptyList()
    }

    private fun <T> readArray(key: String, mapper: (JSONObject) -> T): List<T> = try {
        val array = JSONArray(prefs.getString(key, "[]").orEmpty())
        (0 until array.length()).map { mapper(array.getJSONObject(it)) }
    } catch (_: Exception) {
        emptyList()
    }

    private fun <T> writeArray(key: String, values: List<T>, mapper: (T) -> JSONObject) {
        val array = JSONArray()
        values.forEach { array.put(mapper(it)) }
        prefs.edit().putString(key, array.toString()).apply()
    }
}
