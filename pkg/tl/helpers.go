package tl

import "fmt"

// Ptr returns a pointer to a copy of v (useful for optional TL fields).
func Ptr[T any](v T) *T {
	return &v
}

// FromBool converts a Go bool into a boxed BoolClass.
func FromBool(v bool) BoolClass {
	if v {
		return &BoolTrue{}
	}
	return &BoolFalse{}
}

// IsTrue returns true if v is *BoolTrue.
func IsTrue(v BoolClass) bool {
	if v == nil {
		return false
	}
	_, ok := v.(*BoolTrue)
	return ok
}

// VectorObject represents a boxed TL Vector<T> of boxed Object elements.
type VectorObject[T Object] struct {
	Items []T
}

func (*VectorObject[T]) TypeID() uint32 { return VectorConstructorID }

func (v *VectorObject[T]) Encode(b *Buffer) error {
	b.PutInt32(int32(len(v.Items)))
	for i := range v.Items {
		if err := EncodeObject(b, v.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (v *VectorObject[T]) Decode(b *Buffer) error {
	n, err := b.Int32()
	if err != nil {
		return err
	}
	if n < 0 {
		return fmt.Errorf("tl: negative vector count %d", n)
	}
	v.Items = make([]T, n)
	for i := 0; i < int(n); i++ {
		obj, err := DecodeObject(b)
		if err != nil {
			return err
		}
		typed, ok := obj.(T)
		if !ok {
			return fmt.Errorf("tl: vector element[%d] unexpected type %T", i, obj)
		}
		v.Items[i] = typed
	}
	return nil
}

// VectorInt32 represents a boxed TL Vector<int>.
type VectorInt32 struct {
	Items []int32
}

func (*VectorInt32) TypeID() uint32 { return VectorConstructorID }

func (v *VectorInt32) Encode(b *Buffer) error {
	b.PutInt32(int32(len(v.Items)))
	for _, x := range v.Items {
		b.PutInt32(x)
	}
	return nil
}

func (v *VectorInt32) Decode(b *Buffer) error {
	n, err := b.Int32()
	if err != nil {
		return err
	}
	v.Items = make([]int32, n)
	for i := range v.Items {
		v.Items[i], err = b.Int32()
		if err != nil {
			return err
		}
	}
	return nil
}

// VectorInt64 represents a boxed TL Vector<long>.
type VectorInt64 struct {
	Items []int64
}

func (*VectorInt64) TypeID() uint32 { return VectorConstructorID }

func (v *VectorInt64) Encode(b *Buffer) error {
	b.PutInt32(int32(len(v.Items)))
	for _, x := range v.Items {
		b.PutInt64(x)
	}
	return nil
}

func (v *VectorInt64) Decode(b *Buffer) error {
	n, err := b.Int32()
	if err != nil {
		return err
	}
	v.Items = make([]int64, n)
	for i := range v.Items {
		v.Items[i], err = b.Int64()
		if err != nil {
			return err
		}
	}
	return nil
}

// VectorString represents a boxed TL Vector<string>.
type VectorString struct {
	Items []string
}

func (*VectorString) TypeID() uint32 { return VectorConstructorID }

func (v *VectorString) Encode(b *Buffer) error {
	b.PutInt32(int32(len(v.Items)))
	for _, x := range v.Items {
		b.PutString(x)
	}
	return nil
}

func (v *VectorString) Decode(b *Buffer) error {
	n, err := b.Int32()
	if err != nil {
		return err
	}
	if n < 0 {
		return fmt.Errorf("tl: negative vector count %d", n)
	}
	v.Items = make([]string, n)
	for i := range v.Items {
		v.Items[i], err = b.String()
		if err != nil {
			return err
		}
	}
	return nil
}
