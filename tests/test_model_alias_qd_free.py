#!/usr/bin/env python3
"""Qoder 侧免费型号进链的回归（2026-11-06）。

背景：Qoder 的 Qwen3.8-Flash（catalog key qfmodel）price_factor 0.0、is_free=true，
而 model_alias 的条目只来自 provider_config 的 personalModelIds。白名单补建原本
只按「裸型号名」去重，Qwen3.8-Flash 已被 OC 的 messages 条目占位，于是 QD 那条
免费跳被静默吞掉 —— 名单写了等于没写。

时效：2026-12-21 用户口径改窄 —— Qoder 只收录免费权益（is_free）/ 0 价型号
与 DeepSeek 系（model_alias.qd_included / qoder_sync.in_scope）。Qwen3.8-Flash
的免费窗口已关（is_free=false），QD 跳已撤，只剩 QW 首跳（0.0）；下面两条
硬约束只对仍在收录范围的 QD 条目（如 Qwen3.8-Max）生效。

两条硬约束：
1. 白名单里显式写了渠道前缀（chat:qoder:…）的条目必须带 explicit_channel，
   否则 main() 的裸名去重会把新渠道的跳当重复丢掉；
2. QD(0.0) 与 OC 的 messages 跳必须并成同一条链（MERGE_ACROSS_PROTOCOL +
   MERGE_FREE_GB），Qwen-3.8-Flash 只有一个显示名，链首是 QD。
"""
from __future__ import annotations

import importlib.util
import json
import os
import sys
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "tools"))
spec = importlib.util.spec_from_file_location("model_alias", HERE.parent / "tools" / "model_alias.py")
assert spec and spec.loader
ma = importlib.util.module_from_spec(spec)
sys.modules["model_alias"] = ma
spec.loader.exec_module(ma)

ALIAS_MAP = Path(os.path.expanduser("~/.zcode/v2/model-alias-map.json"))


class WhitelistExplicitChannelTest(unittest.TestCase):
    def test_explicit_channel_prefix_is_marked(self) -> None:
        items = ma.whitelist_items(["chat:qoder:Qwen3.8-Flash"])
        self.assertEqual(len(items), 1)
        item = items[0]
        self.assertEqual(item["channel"], "QD")
        self.assertEqual(item["upstream"], "Qwen3.8-Flash")
        self.assertTrue(item.get("explicit_channel"))

    def test_bare_name_is_not_marked(self) -> None:
        # 没写渠道前缀时 classify 只能猜（Qwen3.8-Max 会被猜成 OC），
        # 这种条目必须继续走裸名去重，否则会与已在 QD 下的同一条重复。
        items = ma.whitelist_items(["chat:Qwen3.8-Max"])
        self.assertEqual(len(items), 1)
        self.assertFalse(items[0].get("explicit_channel"))

    def test_cn_prefix_is_marked(self) -> None:
        items = ma.whitelist_items(["chat:cn:hy4std"])
        self.assertEqual(items[0]["channel"], "WB")
        self.assertTrue(items[0].get("explicit_channel"))


class QwenFlashChainTest(unittest.TestCase):
    """状态回归：跑过 --apply 的机器上，Qwen-3.8-Flash 必须有一条带 QD 首跳的链。"""

    def setUp(self) -> None:
        if not ALIAS_MAP.exists():
            self.skipTest("没有 model-alias-map.json")
        data = json.loads(ALIAS_MAP.read_text(encoding="utf-8"))
        self.models = data.get("models") or {}
        # 渠道级隐藏开关：OC 被 hide 时，alias chain 里的 OC 跳会被移除，
        # 依赖「OC 付费兜底跳存在」的断言必须先让路（否则与本轮新语义冲突）。
        hidden_path = Path(os.path.expanduser("~/.zcode/v2/model-hidden.json"))
        try:
            hidden = json.loads(hidden_path.read_text(encoding="utf-8"))
            chans = hidden.get("channels") if isinstance(hidden, dict) else {}
            self.hidden_channels = {str(k).upper() for k, v in (chans or {}).items()
                                    if v is not False}
        except (FileNotFoundError, json.JSONDecodeError, OSError):
            self.hidden_channels = set()

    def test_qw_leads_and_qd_only_if_free(self) -> None:
        """链首必须是 QW（千问官方预付额度）；QD 跳只在免费权益/0 价或 DeepSeek 系时存在。

        2026-12-21 口径：Qoder 只收录免费权益（is_free）/ 0 价与 DeepSeek。Qwen3.8-Flash
        的免费窗口已关（is_free=false），QD 跳已撤，链只剩 QW 首跳（0.0），不得残留 QD。
        若将来它重新免费（is_free/0 价），QD 跳可以回来 —— 期望值直接按 qd_prices 记录判。
        """
        entry = self.models.get("Qwen-3.8-Flash")
        if entry is None:
            self.skipTest("当前配置没有 Qwen-3.8-Flash")
        chain = entry.get("chain") or []
        self.assertTrue(chain, "Qwen-3.8-Flash 链为空")
        head = chain[0]
        self.assertEqual(head.get("channel"), "QW", f"链首不是 QW：{head}")
        self.assertEqual(head.get("protocol"), "messages", f"QW 跳必须是 messages：{head}")
        self.assertEqual(head.get("price"), 0.0, f"QW 跳在预付额度内应记 0 价：{head}")
        qd = ma.qd_prices()
        rec = qd.get("Qwen3.8-Flash")
        expected_qd = isinstance(rec, dict) and (
            bool(rec.get("is_free")) or float(rec.get("price") or 0) <= 0
        )
        self.assertEqual(
            any(hop.get("channel") == "QD" for hop in chain),
            expected_qd,
            f"QD 跳与免费/DeepSeek 口径不一致（is_free={rec.get('is_free') if isinstance(rec, dict) else None}）：{chain}",
        )

    def test_no_duplicate_display_name(self) -> None:
        # 合并后不允许再出现 Qwen-3.8-Flash-Msg / -Resp 这类同型号分身。
        for name in self.models:
            self.assertFalse(
                name.startswith("Qwen-3.8-Flash-"),
                f"出现了同型号分身：{name}",
            )


if __name__ == "__main__":
    unittest.main()
