package com.yanhuang.sdk.demo.ui.components

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

@Composable
fun PrivacyGate(agreed: Boolean, onAgree: () -> Unit) {
    if (agreed) return
    var showDialog by remember { mutableStateOf(false) }
    Card(
        modifier = Modifier.fillMaxWidth(),
        onClick = { showDialog = true },
    ) {
        Column(Modifier.padding(18.dp)) {
            Text("隐私授权", style = MaterialTheme.typography.titleLarge)
            Spacer(Modifier.height(8.dp))
            Text("点击同意后，Demo 才会读取设备信息、拉取配置并上报商城行为事件。")
            Spacer(Modifier.height(8.dp))
            Text("同意隐私政策", color = MaterialTheme.colorScheme.primary)
        }
    }
    if (showDialog) {
        AlertDialog(
            onDismissRequest = { showDialog = false },
            title = { Text("用户协议与隐私政策") },
            text = {
                Text(
                    "本演示应用会采集设备品牌、型号、系统版本、应用版本，并上报商品浏览、加入购物车和订单转化事件，用于远程配置与 AB 实验演示。"
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    showDialog = false
                    onAgree()
                }) { Text("同意") }
            },
            dismissButton = {
                TextButton(onClick = { showDialog = false }) { Text("暂不同意") }
            },
        )
    }
}
