package main

func TestArtGenerator(t *testing.T){
	tests := []struct{
		name string
		filename string
		input string
		expectedLines int
		wantErr bool
	}{
				{name: "Empty Input produces nothing", filename: "standard.txt", input: "hello", expectedLines: 8, wantErr: false},
	}
	}
}