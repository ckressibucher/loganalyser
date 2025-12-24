package types

// Stream represents a stream of records for efficient processing
type Stream <-chan *Record

// Processor is an interface that processes records in a stream
type Processor interface {
	Process(input Stream) Stream
}

// Source is an interface that generates a stream of records
type Source interface {
	Stream() Stream
}

// Sink is an interface that consumes a stream of records
type Sink interface {
	Consume(input Stream) error
}
