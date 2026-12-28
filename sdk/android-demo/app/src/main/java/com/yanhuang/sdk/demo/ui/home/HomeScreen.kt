package com.yanhuang.sdk.demo.ui.home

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
import androidx.compose.material3.AssistChip
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.yanhuang.sdk.demo.BuildConfig
import com.yanhuang.sdk.demo.DemoViewModel
import com.yanhuang.sdk.demo.data.AppState
import com.yanhuang.sdk.demo.ui.Routes
import com.yanhuang.sdk.demo.ui.components.PrivacyGate

@Composable
fun HomeScreen(viewModel: DemoViewModel, navigate: (String) -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    LaunchedEffect(Unit) { viewModel.trackScreen("home") }

    Column(
        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Card(colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer)) {
            Column(Modifier.padding(20.dp)) {
                Text(
                    state.welcomeTitle(),
                    style = MaterialTheme.typography.headlineSmall,
                )
                Spacer(Modifier.height(8.dp))
                Text(
                    if (state.privacyAgreed) "远程配置、AB 实验和事件埋点已开启" else "同意隐私政策后才会读取设备信息并上报业务事件",
                    style = MaterialTheme.typography.bodyMedium,
                )
                Spacer(Modifier.height(12.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    AssistChip(onClick = { navigate(Routes.PRODUCTS) }, label = { Text("开始选购") })
                    if (state.variantId.isNotBlank()) {
                        AssistChip(onClick = {}, label = { Text("变体 ${state.variantId.takeLast(4)}") }, enabled = false)
                    }
                }
            }
        }

        PrivacyGate(agreed = state.privacyAgreed, onAgree = viewModel::agreePrivacy)

        Card {
            Column(Modifier.padding(18.dp)) {
                Text("今日推荐", style = MaterialTheme.typography.titleLarge)
                Spacer(Modifier.height(8.dp))
                Text(state.recommendation(), style = MaterialTheme.typography.bodyMedium)
                Spacer(Modifier.height(12.dp))
                Text(
                    """
                    环境：${BuildConfig.ENVIRONMENT}
                    项目：${BuildConfig.PROJECT_ID}
                    配置组：${BuildConfig.GROUP_CODE}
                    配置版本：${state.configVersion}
                    最大重试：${state.maxRetry()}
                    功能开关：${state.featureEnabled()}
                    """.trimIndent(),
                    style = MaterialTheme.typography.bodySmall,
                )
                Spacer(Modifier.height(12.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Button(onClick = viewModel::refreshConfig, modifier = Modifier.weight(1f)) {
                        if (state.loading) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.height(18.dp))
                        else Text("刷新配置")
                    }
                    OutlinedButton(onClick = viewModel::refreshConfig, modifier = Modifier.weight(1f)) {
                        Text("重新同步")
                    }
                }
                state.error?.let {
                    Spacer(Modifier.height(10.dp))
                    Text(it, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                }
            }
        }

        Card {
            Column(Modifier.padding(18.dp)) {
                Text("实时事件日志", style = MaterialTheme.typography.titleLarge)
                Spacer(Modifier.height(10.dp))
                if (state.logs.isEmpty()) {
                    Text("暂无事件", style = MaterialTheme.typography.bodyMedium)
                } else {
                    state.logs.take(12).forEach {
                        Text(it, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(vertical = 2.dp))
                    }
                }
            }
        }
    }
}

private fun AppState.welcomeTitle(): String =
    configs["welcome_title"]?.string?.takeIf { it.isNotBlank() } ?: "星穹演示商城"

private fun AppState.recommendation(): String =
    configs["recommendation_text"]?.string?.takeIf { it.isNotBlank() } ?: "根据远程配置展示推荐内容"

private fun AppState.maxRetry(): Int = configs["max_retry"]?.int ?: 3

private fun AppState.featureEnabled(): Boolean = configs["demo_feature_enabled"]?.boolean ?: true
