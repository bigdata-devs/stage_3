package mongodb

import "context"

type DatamartReader struct {
	client Client
}

func NewDatamartReader(client Client) DatamartReader {
	return DatamartReader{client: client}
}

func (reader DatamartReader) published(ctx context.Context) (versionCollections, error) {
	return reader.client.publishedCollections(ctx)
}
