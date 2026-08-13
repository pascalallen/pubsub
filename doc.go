// Package pubsub provides a small, concurrency-safe, in-memory
// publish/subscribe primitive built on Go channels.
//
// A Topic fans out each published Message to every current Subscriber's
// own buffered channel. Subscribers receive messages by ranging over
// Subscriber.C, which is closed when the subscriber is removed with
// Topic.Unsubscribe or when the topic is shut down with Topic.Close.
package pubsub
