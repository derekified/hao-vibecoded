"""T2 preflight and compose firmware class (BridgePatcher-derived behaviour)."""
import importlib.util
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
T2 = ROOT / 'release' / 'host-tools' / 't2'


def _load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    sys.modules[name] = mod
    spec.loader.exec_module(mod)
    return mod


models = _load('hao_t2_models', T2 / 'models.py')
# Load preflight with models already registered for nested imports.
sys.modules['hao_t2_models'] = models
preflight = _load('hao_t2_preflight', T2 / 'preflight.py')


class TestT2Models(unittest.TestCase):
    def test_macbookpro154(self):
        self.assertTrue(models.is_t2('MacBookPro15,4'))
        self.assertFalse(models.is_t2('MacBookPro9,2'))


class TestT2Preflight(unittest.TestCase):
    def test_non_t2_na(self):
        st = preflight.T2HostState(host_model='MacBookPro9,2')
        res = preflight.evaluate_t2_preflight(st, 'MacBookPro9,2')
        self.assertEqual(res.status, 'not_applicable')

    def test_blocks_external_boot(self):
        st = preflight.T2HostState(
            host_model='MacBookPro15,4',
            coprocessor_version=preflight.T2_COPROCESSOR_VERSION,
            bridge_build='24P6005',
            external_boot_allowed=False,
        )
        res = preflight.evaluate_t2_preflight(st, 'MacBookPro15,4')
        self.assertTrue(res.blocked)


if __name__ == '__main__':
    unittest.main()