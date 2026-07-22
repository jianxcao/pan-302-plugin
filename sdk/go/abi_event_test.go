package pan302plugin

import (
	"testing"

	pb "github.com/jianxcao/pan-302-plugin/gen/go/plugin/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestDecodeEventPayload(t *testing.T) {
	tests := []struct {
		name  string
		event proto.Message
		want  any
	}{
		{name: "strm", event: &pb.StrmEvent{Event: "strm.created"}, want: &pb.StrmEvent{}},
		{name: "media", event: &pb.MediaEvent{Event: "media.item.added"}, want: &pb.MediaEvent{}},
		{name: "resource", event: &pb.ResourceReadyEvent{Event: "resource.ready"}, want: &pb.ResourceReadyEvent{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload, err := proto.Marshal(tt.event)
			require.NoError(t, err)
			decoded, err := decodeEventPayload(payload)
			require.NoError(t, err)
			require.IsType(t, tt.want, decoded)
		})
	}
}

func TestDecodeEventPayloadRejectsUnknownEvent(t *testing.T) {
	payload, err := proto.Marshal(&pb.StrmEvent{Event: "unknown.created"})
	require.NoError(t, err)
	_, err = decodeEventPayload(payload)
	require.ErrorContains(t, err, "unsupported event")
}

func TestDriverEventInfoSpaceIDKeepsExistingWireFields(t *testing.T) {
	driver := &pb.DriverEventInfo{
		Id: "driver-1", Name: "cookie", Type: "115", TypeGroup: "115", SpaceId: "main",
	}
	payload, err := proto.Marshal(driver)
	require.NoError(t, err)
	var decoded pb.DriverEventInfo
	require.NoError(t, proto.Unmarshal(payload, &decoded))
	require.Equal(t, "driver-1", decoded.Id)
	require.Equal(t, "115", decoded.TypeGroup)
	require.Equal(t, "main", decoded.SpaceId)
	require.Equal(t, protoreflect.FieldNumber(5), decoded.ProtoReflect().Descriptor().Fields().ByName("space_id").Number())
}
