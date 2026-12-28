package com.yanhuang.sdk.demo.ui.cart

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.yanhuang.sdk.demo.DemoViewModel

@Composable
fun CartScreen(viewModel: DemoViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    if (state.cart.isEmpty()) {
        Column(Modifier.fillMaxSize(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
            Text("购物车为空", style = MaterialTheme.typography.titleLarge)
            Spacer(Modifier.height(8.dp))
            Text("从商品页添加演示商品")
        }
        return
    }

    LazyColumn(
        modifier = Modifier.fillMaxSize().padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        items(state.cart, key = { it.product.id }) { item ->
            Card(Modifier.fillMaxWidth()) {
                Row(Modifier.padding(16.dp), verticalAlignment = Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) {
                        Text(item.product.name, style = MaterialTheme.typography.titleMedium)
                        Text("¥%.2f".format(item.product.price), color = MaterialTheme.colorScheme.primary)
                    }
                    OutlinedButton(onClick = { viewModel.updateQuantity(item.product.id, item.quantity - 1) }) { Text("−") }
                    Text(" ${item.quantity} ", modifier = Modifier.padding(horizontal = 8.dp))
                    Button(onClick = { viewModel.updateQuantity(item.product.id, item.quantity + 1) }) { Text("+") }
                }
            }
        }
        item {
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(18.dp)) {
                    Text("订单金额", style = MaterialTheme.typography.titleMedium)
                    Spacer(Modifier.height(6.dp))
                    Text("¥%.2f".format(state.cart.sumOf { it.subtotal }), style = MaterialTheme.typography.headlineSmall)
                    Spacer(Modifier.height(14.dp))
                    Button(
                        modifier = Modifier.fillMaxWidth(),
                        enabled = state.privacyAgreed,
                        onClick = { viewModel.checkout() },
                    ) { Text("提交订单并上报转化") }
                    if (!state.privacyAgreed) {
                        Spacer(Modifier.height(8.dp))
                        Text("请先在首页完成隐私授权", color = MaterialTheme.colorScheme.error)
                    }
                }
            }
        }
    }
}
