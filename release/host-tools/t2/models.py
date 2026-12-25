"""T2 Mac model list (BridgePatcher datasets/model_array.T2Macs)."""

T2_MODELS = frozenset({
    'MacBookAir8,1', 'MacBookAir8,2', 'MacBookAir9,1',
    'MacBookPro15,1', 'MacBookPro15,2', 'MacBookPro15,3', 'MacBookPro15,4',
    'MacBookPro16,1', 'MacBookPro16,2', 'MacBookPro16,3', 'MacBookPro16,4',
    'MacPro7,1', 'Macmini8,1', 'iMac20,1', 'iMac20,2', 'iMacPro1,1',
})


def is_t2(model: str) -> bool:
    return model in T2_MODELS