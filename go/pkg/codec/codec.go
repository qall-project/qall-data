package codec

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/ipfs/go-cid"
	"github.com/ipld/go-ipld-prime/codec/dagcbor"
	"github.com/ipld/go-ipld-prime/datamodel"
	"github.com/ipld/go-ipld-prime/node/basicnode"
	mh "github.com/multiformats/go-multihash"
)

type Codec interface {
	Encode(v any) (hash string, data []byte, err error)
	Decode(raw []byte) (any, error)
	DecodeMap(raw []byte) (map[string]any, error)
}

var defaultCIDPrefix = cid.Prefix{
	Version:  1,
	Codec:    cid.DagCBOR,
	MhType:   mh.SHA2_256,
	MhLength: -1,
}

type DagCBORCodec struct{}

var DefaultCodec Codec = DagCBORCodec{}

func (DagCBORCodec) Encode(v any) (string, []byte, error) {
	node, err := toIPLDNode(v)
	if err != nil {
		return "", nil, fmt.Errorf("build ipld node: %w", err)
	}

	var buf bytes.Buffer
	if err := dagcbor.Encode(node, &buf); err != nil {
		return "", nil, fmt.Errorf("encode dag-cbor: %w", err)
	}

	raw := buf.Bytes()
	c, err := defaultCIDPrefix.Sum(raw)
	if err != nil {
		return "", nil, fmt.Errorf("compute cid: %w", err)
	}

	return c.String(), raw, nil
}

func (DagCBORCodec) Decode(raw []byte) (any, error) {
	nb := basicnode.Prototype.Any.NewBuilder()
	if err := dagcbor.Decode(nb, bytes.NewReader(raw)); err != nil {
		return nil, fmt.Errorf("decode dag-cbor: %w", err)
	}

	return fromIPLDNode(nb.Build())
}

func (c DagCBORCodec) DecodeMap(raw []byte) (map[string]any, error) {
	val, err := c.Decode(raw)
	if err != nil {
		return nil, err
	}

	m, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected dag-cbor map, got %T", val)
	}

	return m, nil
}

func toIPLDNode(v any) (datamodel.Node, error) {
	nb := basicnode.Prototype.Any.NewBuilder()
	if err := assignValue(nb, v); err != nil {
		return nil, err
	}

	return nb.Build(), nil
}

func assignValue(a datamodel.NodeAssembler, v any) error {
	if v == nil {
		return a.AssignNull()
	}

	switch val := v.(type) {
	case bool:
		return a.AssignBool(val)
	case string:
		return a.AssignString(val)
	case *string:
		if val == nil {
			return a.AssignNull()
		}
		return a.AssignString(*val)
	case []byte:
		if val == nil {
			return a.AssignNull()
		}
		return a.AssignBytes(val)
	case int:
		return a.AssignInt(int64(val))
	case *int:
		if val == nil {
			return a.AssignNull()
		}
		return a.AssignInt(int64(*val))
	case int64:
		return a.AssignInt(val)
	case *int64:
		if val == nil {
			return a.AssignNull()
		}
		return a.AssignInt(*val)
	case int32:
		return a.AssignInt(int64(val))
	case float64:
		return a.AssignFloat(val)
	case float32:
		return a.AssignFloat(float64(val))
	case []string:
		if val == nil {
			return a.AssignNull()
		}
		la, err := a.BeginList(int64(len(val)))
		if err != nil {
			return err
		}
		for _, item := range val {
			if err := la.AssembleValue().AssignString(item); err != nil {
				return err
			}
		}
		return la.Finish()
	case []any:
		if val == nil {
			return a.AssignNull()
		}
		la, err := a.BeginList(int64(len(val)))
		if err != nil {
			return err
		}
		for _, item := range val {
			if err := assignValue(la.AssembleValue(), item); err != nil {
				return err
			}
		}
		return la.Finish()
	case map[string]string:
		if val == nil {
			return a.AssignNull()
		}
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sortDAGCBORKeys(keys)

		ma, err := a.BeginMap(int64(len(keys)))
		if err != nil {
			return err
		}
		for _, k := range keys {
			va, err := ma.AssembleEntry(k)
			if err != nil {
				return err
			}
			if err := va.AssignString(val[k]); err != nil {
				return err
			}
		}
		return ma.Finish()
	case map[string]any:
		if val == nil {
			return a.AssignNull()
		}
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sortDAGCBORKeys(keys)

		ma, err := a.BeginMap(int64(len(keys)))
		if err != nil {
			return err
		}
		for _, k := range keys {
			va, err := ma.AssembleEntry(k)
			if err != nil {
				return err
			}
			if err := assignValue(va, val[k]); err != nil {
				return err
			}
		}
		return ma.Finish()
	default:
		return fmt.Errorf("unsupported dag-cbor value type %T", v)
	}
}

func sortDAGCBORKeys(keys []string) {
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) < len(keys[j])
		}
		return keys[i] < keys[j]
	})
}

func fromIPLDNode(n datamodel.Node) (any, error) {
	switch n.Kind() {
	case datamodel.Kind_Null:
		return nil, nil
	case datamodel.Kind_Bool:
		return n.AsBool()
	case datamodel.Kind_Int:
		return n.AsInt()
	case datamodel.Kind_Float:
		return n.AsFloat()
	case datamodel.Kind_String:
		return n.AsString()
	case datamodel.Kind_Bytes:
		b, err := n.AsBytes()
		if err != nil {
			return nil, err
		}
		return append([]byte(nil), b...), nil
	case datamodel.Kind_List:
		out := make([]any, 0, n.Length())
		it := n.ListIterator()
		for !it.Done() {
			_, v, err := it.Next()
			if err != nil {
				return nil, err
			}
			decoded, err := fromIPLDNode(v)
			if err != nil {
				return nil, err
			}
			out = append(out, decoded)
		}
		return out, nil
	case datamodel.Kind_Map:
		out := make(map[string]any, n.Length())
		it := n.MapIterator()
		for !it.Done() {
			k, v, err := it.Next()
			if err != nil {
				return nil, err
			}
			ks, err := k.AsString()
			if err != nil {
				return nil, err
			}
			decoded, err := fromIPLDNode(v)
			if err != nil {
				return nil, err
			}
			out[ks] = decoded
		}
		return out, nil
	case datamodel.Kind_Link:
		l, err := n.AsLink()
		if err != nil {
			return nil, err
		}
		return l.String(), nil
	default:
		return nil, fmt.Errorf("unsupported ipld kind %v", n.Kind())
	}
}
