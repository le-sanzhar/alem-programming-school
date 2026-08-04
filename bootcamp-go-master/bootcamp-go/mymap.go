package bootcamp

type KeyValue struct {
	Key   string
	Value interface{}
}

type MyMap struct {
	data []KeyValue
}

func (m *MyMap) Set(k string, v interface{}) {
	for i, kv := range m.data {
		if kv.Key == k {
			m.data[i].Value = v
			return
		}
	}

	m.data = append(m.data, KeyValue{Key: k, Value: v})
}

func (m *MyMap) Get(k string) interface{} {
	for _, kv := range m.data {
		if kv.Key == k {
			return kv.Value
		}
	}
	return nil
}

func (m *MyMap) Has(k string) bool {
	for _, kv := range m.data {
		if kv.Key == k {
			return true
		}
	}
	return false
}

func (m *MyMap) Delete(k string) {
	for i, kv := range m.data {
		if kv.Key == k {
			m.data = append(m.data[:i], m.data[i+1:]...)
			return
		}
	}
}

func (m *MyMap) Items() []KeyValue {
	return m.data
}
