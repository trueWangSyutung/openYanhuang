package com.yanhuang.sdk.demo

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.ui.Modifier
import androidx.lifecycle.viewmodel.compose.viewModel
import com.yanhuang.sdk.demo.ui.DemoApp
import com.yanhuang.sdk.demo.ui.theme.YanHuangDemoTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        setContent {
            YanHuangDemoTheme {
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = MaterialTheme.colorScheme.background,
                ) {
                    val repository = (application as DemoApplication).repository
                    val viewModel: DemoViewModel = viewModel { DemoViewModel(repository) }
                    DemoApp(viewModel)
                }
            }
        }
    }
}
