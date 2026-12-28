package com.yanhuang.sdk.demo.ui.profile

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.yanhuang.sdk.demo.BuildConfig
import com.yanhuang.sdk.demo.DemoViewModel

@Composable
fun ProfileScreen(viewModel: DemoViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    var nickname by remember(state.nickname) { mutableStateOf(state.nickname) }

    Column(
        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Card {
            Column(Modifier.padding(18.dp)) {
                Text("账户资料", style = MaterialTheme.typography.titleLarge)
                Spacer(Modifier.height(12.dp))
                OutlinedTextField(
                    value = nickname,
                    onValueChange = { nickname = it },
                    label = { Text("昵称") },
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(10.dp))
                Button(onClick = { viewModel.setNickname(nickname) }) { Text("保存昵称") }
            }
        }

        Card {
            Column(Modifier.padding(18.dp)) {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                    Text("隐私授权", style = MaterialTheme.typography.titleLarge)
                    Switch(checked = state.privacyAgreed, onCheckedChange = {
                        if (it) viewModel.agreePrivacy() else viewModel.revokePrivacy()
                    })
                }
                Spacer(Modifier.height(8.dp))
                Text("设备 ID：${state.deviceId}", style = MaterialTheme.typography.bodySmall)
                Text("协议版本：${state.policyVersion.ifBlank { "未记录" }}", style = MaterialTheme.typography.bodySmall)
                Text("实验变体：${state.variantId.ifBlank { "未命中" }}", style = MaterialTheme.typography.bodySmall)
            }
        }

        Card {
            Column(Modifier.padding(18.dp)) {
                Text("SDK 配置", style = MaterialTheme.typography.titleLarge)
                Spacer(Modifier.height(8.dp))
                Text("Server：${BuildConfig.SERVER_URL}")
                Text("Project：${BuildConfig.PROJECT_ID}")
                Text("Environment：${BuildConfig.ENVIRONMENT}")
                Text("Group：${BuildConfig.GROUP_CODE}")
                Text("Experiment：${BuildConfig.EXPERIMENT_ID.ifBlank { "未配置" }}")
                Spacer(Modifier.height(10.dp))
                OutlinedButton(onClick = viewModel::refreshConfig) { Text("刷新远程配置") }
            }
        }

        Card {
            Column(Modifier.padding(18.dp)) {
                Text("最近订单", style = MaterialTheme.typography.titleLarge)
                Spacer(Modifier.height(8.dp))
                if (state.orders.isEmpty()) Text("暂无订单") else state.orders.take(5).forEach {
                    Text("${it.id}  ¥%.2f".format(it.amount))
                }
            }
        }

        Card {
            Column(Modifier.padding(18.dp)) {
                Text("事件日志", style = MaterialTheme.typography.titleLarge)
                Spacer(Modifier.height(8.dp))
                if (state.logs.isEmpty()) Text("暂无日志") else state.logs.take(20).forEach {
                    Text(it, style = MaterialTheme.typography.bodySmall)
                }
                Spacer(Modifier.height(10.dp))
                OutlinedButton(onClick = viewModel::clearLogs) { Text("清空日志") }
            }
        }
    }
}
