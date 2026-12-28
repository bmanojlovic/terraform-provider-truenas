import json
import unittest
from pathlib import Path

from generator.schema import is_complex_object


class TestIsComplexObject(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        root = Path(__file__).resolve().parent.parent
        spec_path = root / "truenas-methods-25.10.1.json"
        with spec_path.open() as handle:
            data = json.load(handle)
        accepts = data["methods"]["sharing.smb.create"]["accepts"]
        create = accepts[0] if isinstance(accepts, list) else accepts
        cls.smb_options = create["properties"]["options"]

    def test_sharing_smb_options_is_complex(self):
        self.assertTrue(is_complex_object(self.smb_options))

    def test_plain_string_is_not_complex(self):
        self.assertFalse(is_complex_object({"type": "string"}))

    def test_nullable_string_anyof_is_not_complex(self):
        schema = {
            "anyOf": [
                {"type": "string"},
                {"type": "null"},
            ]
        }
        self.assertFalse(is_complex_object(schema))

    def test_nested_object_variant_is_complex(self):
        schema = {
            "anyOf": [
                {"type": "null"},
                {"oneOf": [{"type": "string"}, {"type": "object", "properties": {}}]},
            ]
        }
        self.assertTrue(is_complex_object(schema))


if __name__ == "__main__":
    unittest.main()
