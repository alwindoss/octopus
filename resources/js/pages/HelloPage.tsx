
interface Props {
    currentTime: string
}

function HelloPage(p: Props) {
    return (
        <>
            <h1>Hello Page</h1>
            <p>{p.currentTime}</p>
        </>
    )
}

export default HelloPage;