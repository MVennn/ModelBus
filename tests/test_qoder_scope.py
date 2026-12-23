#!/usr/bin/env python3
"""Qoder 收录口径单测（2026-12-21 用户口径）：只收免费权益(is_free)/0 价 + DeepSeek 系。

覆盖两处同口径实现：
  * tools/model_alias.py  qd_included()  —— 过滤 alias 链里存量/白名单补入的 QD 跳；
  * providers/qoder/qoder_sync.py in_scope()/select_models() —— 写 qoder: 种子前先筛。
"""
from __future__ import annotations

import importlib.util
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
spec = importlib.util.spec_from_file_location("model_alias", ROOT / "tools" / "model_alias.py")
assert spec and spec.loader
ma = importlib.util.module_from_spec(spec)
sys.modules["model_alias"] = ma
spec.loader.exec_module(ma)

spec2 = importlib.util.spec_from_file_location("qoder_sync_under_test", ROOT / "providers" / "qoder" / "qoder_sync.py")
assert spec2 and spec2.loader
qs = importlib.util.module_from_spec(spec2)
sys.modules["qoder_sync_under_test"] = qs
spec2.loader.exec_module(qs)


class QoderIncludedTest(unittest.TestCase):
    """model_alias.qd_included：非 QD 放行；QD 只认免费权益/0 价/DeepSeek 系。"""

    def test_scope_matrix(self) -> None:
        qd = {
            "FreeFlag": {"price": 0.5, "is_free": True},
            "ZeroPrice": {"price": 0.0, "is_free": False},
            "Paid": {"price": 0.1, "is_free": False},
            "DeepSeek-V4-Pro": {"price": 0.5, "is_free": False},
        }
        inc = ma.qd_included
        self.assertTrue(inc({"channel": "WB", "upstream": "Paid"}, qd), "非 QD 跳必须放行")
        self.assertTrue(inc({"channel": "QD", "upstream": "FreeFlag"}, qd), "is_free=True 应收")
        self.assertTrue(inc({"channel": "QD", "upstream": "ZeroPrice"}, qd), "0 价应收")
        self.assertTrue(inc({"channel": "QD", "upstream": "DeepSeek-V4-Pro"}, qd), "DeepSeek 系应收")
        self.assertTrue(inc({"channel": "QD", "upstream": "deepseek-flash"}, qd), "DeepSeek 按名称不区分大小写")
        self.assertFalse(inc({"channel": "QD", "upstream": "Paid"}, qd), "付费非 DeepSeek 的 QD 跳要剔除")
        self.assertFalse(inc({"channel": "QD", "upstream": "Unknown"}, qd), "无 QD 记录不能当免费")


class QoderSyncScopeTest(unittest.TestCase):
    """qoder_sync.in_scope / select_models 与 model_alias 同口径。"""

    def test_in_scope(self) -> None:
        self.assertTrue(qs.in_scope({"id": "Qwen3.8-Max", "price_factor": 0.5, "is_free": True}))
        self.assertTrue(qs.in_scope({"id": "Qwen3.8-Max", "name": "Qwen3.8-Max", "price_factor": 0.0}))
        self.assertTrue(qs.in_scope({"id": "DeepSeek-V4-Pro", "price_factor": 0.5}))
        self.assertTrue(qs.in_scope({"id": "DeepSeek-Flash", "price_factor": 0.1, "is_free": False}))
        self.assertFalse(qs.in_scope({"id": "Qwen3.8-Flash", "price_factor": 0.1, "is_free": False}))
        self.assertFalse(qs.in_scope({"id": "GLM-5.3-Flash", "price_factor": 0.1}))

    def test_select_models_filters_scope_and_keeps_disabled_for_diagnostics(self) -> None:
        models = [
            {"id": "Qwen3.8-Flash", "price_factor": 0.1, "enabled": True, "is_free": False},
            {"id": "GLM-5.3-Flash", "price_factor": 0.1, "enabled": True},
            {"id": "Qwen3.8-Max", "price_factor": 0.5, "enabled": True, "is_free": True},
            {"id": "DeepSeek-V4-Pro", "price_factor": 0.5, "enabled": True},
            {"id": "DeepSeek-Flash", "price_factor": 0.1, "enabled": True},
            {"id": "FreeZero", "price_factor": 0.0, "enabled": True},
            {"id": "Auto", "price_factor": 0.3, "enabled": True},
            {"id": "DeepSeek-Flash-Disabled", "price_factor": 0.1, "enabled": False},
        ]
        picked, skipped = qs.select_models([dict(m) for m in models], 0.8)
        self.assertEqual({m["id"] for m in picked}, {"Qwen3.8-Max", "DeepSeek-V4-Pro", "DeepSeek-Flash", "FreeZero"})
        text = "\n".join(skipped)
        self.assertIn("Qwen3.8-Flash (out of Qoder scope", text)
        self.assertIn("GLM-5.3-Flash (out of Qoder scope", text)
        self.assertIn("Auto (routing alias)", text)
        self.assertIn("DeepSeek-Flash-Disabled (disabled upstream)", text)
        self.assertFalse(any("DeepSeek-V4-Pro" in s for s in skipped), skipped)

    def test_all_disabled_upstream_preserves_config(self) -> None:
        # 2026-12-23：在范围内模型全被上游禁用时，qoder_sync 应保留现有配置、
        # 返回 0，不把上游健康状态误计成同步失败段。
        import contextlib
        import io
        import json
        import tempfile
        from unittest import mock

        raw = [
            {"id": "DeepSeek-V4-Pro", "enabled": False, "price_factor": 0.5},
            {"id": "DeepSeek-Flash", "enabled": False, "price_factor": 0.1},
            {"id": "Qwen3.8-Flash", "enabled": True, "price_factor": 0.1},
        ]
        cfg = {"config": {"providerConfigRules": [], "modelConfigRules": {"providerModelRules": []}}}
        out = io.StringIO()
        with tempfile.TemporaryDirectory() as td:
            path = Path(td) / "provider_config.json"
            path.write_text(json.dumps(cfg), encoding="utf-8")
            argv = ["qoder_sync.py", "--apply", "--config", str(path), "--extra-realms", ""]
            with mock.patch.object(sys, "argv", argv), \
                 mock.patch.object(qs, "resolve_api_key", return_value="dummy"), \
                 mock.patch.object(qs, "fetch_models", return_value=raw), \
                 contextlib.redirect_stdout(out):
                rc = qs.main()
            self.assertEqual(rc, 0, out.getvalue())
            self.assertIn("全部 disabled upstream，保留现有本地配置", out.getvalue())
            self.assertEqual(json.loads(path.read_text(encoding="utf-8")), cfg)

    def test_empty_scope_still_fails(self) -> None:
        # 上游真返回空清单（非 disabled upstream）时仍要报错，避免静默成功。
        import contextlib
        import io
        import json
        import tempfile
        from unittest import mock

        cfg = {"config": {"providerConfigRules": [], "modelConfigRules": {"providerModelRules": []}}}
        out = io.StringIO()
        with tempfile.TemporaryDirectory() as td:
            path = Path(td) / "provider_config.json"
            path.write_text(json.dumps(cfg), encoding="utf-8")
            argv = ["qoder_sync.py", "--apply", "--config", str(path), "--extra-realms", ""]
            with mock.patch.object(sys, "argv", argv), \
                 mock.patch.object(qs, "resolve_api_key", return_value="dummy"), \
                 mock.patch.object(qs, "fetch_models", return_value=[]), \
                 contextlib.redirect_stdout(out):
                with self.assertRaises(SystemExit):
                    qs.main()


if __name__ == "__main__":
    unittest.main()
